# Brings the running site to the current main: pull, build, back up the
# database, restart, check. Start it with update-voidlink.cmd.
#
# Keep this file ASCII, Windows PowerShell 5.1 misreads anything else.
param(
    # Rebuild even if the site already runs the current main.
    [switch]$Force
)

$ErrorActionPreference = 'Stop'

$publicUrl = 'https://nuggetguild.com'
$localUrl = 'http://localhost:8080/'
$minFreeGB = 20
$revisionLabel = 'org.opencontainers.image.revision'

# Docker's engine crashes when a build takes all of its memory, so builds run
# in a builder with a limit.
$builder = 'voidlink-capped'
$builderMemory = '4000m'
$builderSwap = '5500m'

$siteChanged = $false
$backup = $null
$warnings = @()
$exitCode = 0

function Step($text) {
    Write-Host ''
    Write-Host "== $text" -ForegroundColor Cyan
}

# Throws if the last program failed.
function Assert-Ok($message) {
    if ($LASTEXITCODE -ne 0) { throw $message }
}

# Through cmd, because PowerShell 5.1 turns redirected error output into errors.
function Test-Command($command) {
    cmd /c "$command >nul 2>&1"
    return $LASTEXITCODE -eq 0
}

function Get-HttpStatus($url) {
    return [string](curl.exe -s -o NUL -m 15 -w '%{http_code}' $url)
}

function Get-ContainerId($service) {
    $id = docker compose ps -aq $service
    Assert-Ok "Docker Compose couldn't look up $service. The message above says why."
    return $id | Select-Object -First 1
}

function Start-IfStopped($service) {
    $id = Get-ContainerId $service
    if ($id -and (docker inspect --format '{{.State.Running}}' $id) -eq 'true') { return }
    Write-Host "Starting $service"
    docker compose up -d --no-deps --no-recreate --pull never $service
    Assert-Ok "$service didn't start."
}

function Get-SiteLog($id) {
    $since = docker inspect --format '{{.State.StartedAt}}' $id
    $log = (cmd /c "docker logs --since $since $id 2>&1") -join "`n"
    return $log -replace '\x1b\[[0-9;]*m', ''
}

# The server starts even if a migration failed, so an answer alone isn't enough.
function Wait-Site($id) {
    $deadline = (Get-Date).AddMinutes(3)
    while ($true) {
        $log = Get-SiteLog $id
        if ($log -match '(?m)^.*(Migration operation failed|Failed to create postgres client|Failed to get migrater|Failed to load server config).*$') {
            throw "The database migration failed: $($Matches[0].Trim())"
        }
        $migrated = $log -match 'Migration completed'
        $status = Get-HttpStatus $localUrl
        if ($migrated -and $status -eq '200') { return }
        if ((Get-Date) -gt $deadline) {
            if (-not $migrated) { throw "The log doesn't say that the database migration completed. Look at it with: docker compose logs kite" }
            throw "The site doesn't answer at $localUrl (status $status). Look at the log with: docker compose logs kite"
        }
        Start-Sleep -Seconds 3
    }
}

# Returns a warning if not every bot connected to Discord within a minute.
function Wait-Bots($id) {
    $deadline = (Get-Date).AddMinutes(1)
    while ($true) {
        $log = Get-SiteLog $id
        $total = 0
        if ($log -match 'Populating gateways.*filtered_apps=(\d+)') { $total = [int]$Matches[1] }
        $ready = @([regex]::Matches($log, 'Received ready event.*?app_id=(\S+)') |
            ForEach-Object { $_.Groups[1].Value } | Sort-Object -Unique).Count
        if ($total -gt 0 -and $ready -ge $total) {
            Write-Host "All $total bots are connected."
            return
        }
        if ((Get-Date) -gt $deadline) { return "Only $ready of $total bots have connected to Discord so far." }
        Start-Sleep -Seconds 3
    }
}

function Backup-Database {
    $name = 'kite-{0}.dump' -f (Get-Date -Format 'yyyy-MM-dd-HHmmss')
    $folder = Join-Path $HOME 'voidlink-backups'
    $file = Join-Path $folder $name
    $temp = "/tmp/$name"
    New-Item -ItemType Directory -Force $folder | Out-Null
    try {
        docker compose exec -T postgres pg_dump -U postgres -Fc -f $temp kite
        Assert-Ok 'The database backup failed.'
        # Reads the whole dump, so a broken one is noticed.
        docker compose exec -T postgres pg_restore -f /dev/null $temp
        Assert-Ok "The database backup can't be read back."
        $tables = @(docker compose exec -T postgres pg_restore --list $temp | Select-String 'TABLE DATA').Count
        if ($tables -eq 0) { throw 'The database backup has no tables in it.' }
        $sum = docker compose exec -T postgres sha256sum $temp
        Assert-Ok "The database backup couldn't be checked."
        docker compose cp "postgres:$temp" $file
        Assert-Ok "The database backup couldn't be saved to $folder."
        if ((Get-FileHash $file -Algorithm SHA256).Hash -ne ($sum -split '\s+')[0]) {
            throw 'The saved database backup differs from the original.'
        }
    } finally {
        docker compose exec -T postgres rm -f $temp
    }
    Write-Host "Saved $file ($tables tables)"
    return $file
}

function Build-Image($revision) {
    if (-not (Test-Command "docker buildx inspect $builder")) {
        docker buildx create --name $builder --driver docker-container --driver-opt "memory=$builderMemory" --driver-opt "memory-swap=$builderSwap" --driver-opt restart-policy=no
        Assert-Ok "The builder couldn't be created."
    }
    try {
        docker buildx inspect --bootstrap $builder | Out-Null
        Assert-Ok "The builder didn't start."
        docker update --memory $builderMemory --memory-swap $builderSwap "buildx_buildkit_${builder}0" | Out-Null
        Assert-Ok "The builder's memory couldn't be limited."
        docker buildx build --builder $builder --build-arg "PUBLIC_URL=$publicUrl" --label "$revisionLabel=$revision" -t voidlink:next --load .
        Assert-Ok 'The build failed. The messages above say why.'
    } finally {
        docker buildx stop $builder
    }
}

$mutex = New-Object System.Threading.Mutex($false, 'voidlink-update')
$locked = $false
try {
    try { $locked = $mutex.WaitOne(0) } catch [System.Threading.AbandonedMutexException] { $locked = $true }
    if (-not $locked) { throw 'Another update is already running.' }

    Set-Location (Split-Path $PSScriptRoot -Parent)

    Step 'Checking Docker and disk space'
    # With a time limit, because a crashed engine can leave this hanging.
    $info = Start-Process docker -ArgumentList 'info' -PassThru -WindowStyle Hidden
    $null = $info.Handle
    if (-not $info.WaitForExit(60000)) {
        $info.Kill()
        throw "Docker doesn't respond. Restart Docker Desktop, wait until it's running, and try again."
    }
    if ($info.ExitCode -ne 0) { throw "Docker isn't running. Start Docker Desktop, wait until it's running, and try again." }
    foreach ($drive in @($env:SystemDrive, (Get-Location).Drive.Root) | ForEach-Object { $_.Substring(0, 1).ToUpper() } | Sort-Object -Unique) {
        $freeGB = [math]::Floor((New-Object System.IO.DriveInfo $drive).AvailableFreeSpace / 1GB)
        if ($freeGB -lt $minFreeGB) { throw "Drive ${drive}: has only $freeGB GB free. The update needs $minFreeGB GB." }
        Write-Host "Docker is running, drive ${drive}: has $freeGB GB free."
    }
    $site = Get-ContainerId 'kite'
    if (-not $site) { throw "The site has no container in this folder, so there is nothing to update. Set it up first with: docker compose up -d" }

    Step 'Getting the current main'
    $changes = git status --porcelain --untracked-files=no
    Assert-Ok "Git couldn't read this folder."
    if ($changes) {
        $changes | Write-Host
        throw 'The files above have local changes, which would go live. Commit or undo them first. Nothing was discarded.'
    }
    $before = (Get-FileHash $PSCommandPath).Hash
    git switch main
    Assert-Ok "Git couldn't switch to main."
    git pull --ff-only
    Assert-Ok "Git couldn't update main."
    $revision = git rev-parse HEAD
    if ($revision -ne (git rev-parse origin/main)) { throw 'The local main has commits that are not on GitHub. Push or move them first.' }

    if (-not (Test-Path $PSCommandPath)) { throw 'This script is no longer in main.' }
    if ((Get-FileHash $PSCommandPath).Hash -ne $before) {
        Write-Host 'This script was updated too, starting the new version.'
        $mutex.ReleaseMutex()
        $locked = $false
        $again = @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', $PSCommandPath)
        if ($Force) { $again += '-Force' }
        powershell @again
        exit $LASTEXITCODE
    }

    $runningImage = docker inspect --format '{{.Image}}' $site
    Assert-Ok "Docker couldn't read the site's container."
    $labels = docker inspect --format '{{json .Config.Labels}}' $site | ConvertFrom-Json
    $isCurrent = $labels.$revisionLabel -eq $revision

    Start-IfStopped 'postgres'
    if ($isCurrent -and -not $Force) {
        Step 'The site already runs the current main, only checking it'
        Start-IfStopped 'kite'
    } else {
        Step 'Building the new version (10 to 15 minutes, the site stays up)'
        Build-Image $revision

        Step 'Backing up the database'
        $backup = Backup-Database

        Step 'Restarting the site on the new version'
        # Kept as it is when rebuilding the same version, or it would be lost.
        if (-not $isCurrent) {
            docker tag $runningImage voidlink:previous
            Assert-Ok "The running version couldn't be kept as voidlink:previous."
        }
        $siteChanged = $true
        docker tag voidlink:next voidlink:latest
        Assert-Ok "The new version couldn't be tagged."
        docker image rm voidlink:next | Out-Null
        docker compose up -d --no-deps --pull never kite
        Assert-Ok "The site didn't start."
        $site = Get-ContainerId 'kite'
        if ((docker inspect --format '{{.Image}}' $site) -ne (docker image inspect --format '{{.Id}}' voidlink:latest)) {
            throw "The site isn't running the new version."
        }
    }
    Start-IfStopped 'minio'

    Step 'Checking the site'
    Wait-Site $site
    Write-Host "The database is up to date and $localUrl answers."
    $warnings += @(Wait-Bots $site)
    $status = Get-HttpStatus $publicUrl
    if ($status -eq '200') { Write-Host "$publicUrl answers." }
    else { $warnings += "$publicUrl doesn't answer (status $status), but the site runs on this computer. Check the tunnel or proxy." }

    Write-Host ''
    Write-Host "DONE: the site runs $($revision.Substring(0, 8)), $(git log -1 --format=%s)" -ForegroundColor Green
    if ($backup) { Write-Host "Database backup: $backup" }
    foreach ($warning in $warnings | Where-Object { $_ }) { Write-Host "Warning: $warning" -ForegroundColor Yellow }
} catch {
    $exitCode = 1
    Write-Host ''
    Write-Host "FAILED: $($_.Exception.Message)" -ForegroundColor Red
    if ($siteChanged) {
        Write-Host ''
        Write-Host 'To go back to the version from before, run these in the void folder:'
        Write-Host '  docker tag voidlink:previous voidlink:latest'
        Write-Host '  docker compose up -d --no-deps kite'
        Write-Host 'It may not work if the update changed the database.' -ForegroundColor Yellow
        if ($backup) { Write-Host "The database from before the update is in $backup" }
    } else {
        Write-Host 'The running site was not changed.'
    }
} finally {
    if ($locked) { $mutex.ReleaseMutex() }
}
exit $exitCode
