package cmd

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/kitecloud/kite/kite-service/internal/api/session"
	"github.com/kitecloud/kite/kite-service/internal/config"
	"github.com/kitecloud/kite/kite-service/internal/db/postgres"
	"github.com/kitecloud/kite/kite-service/internal/logging"
	"github.com/urfave/cli/v2"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

var adminCMD = cli.Command{
	Name:  "admin",
	Usage: "Admin commands used for debugging and administration",
	Subcommands: []*cli.Command{
		{
			Name:   "impersonate",
			Usage:  "Impersonate a user by creating a session token that can be injected into the session cookie",
			Action: adminImpersonateCMD,
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:  "user_id",
					Usage: "The ID of the user to impersonate.",
				},
			},
		},
		{
			Name:   "prototype-login",
			Usage:  "Ask for the login of the website's /prototype page and save it in kite.toml",
			Action: adminPrototypeLoginCMD,
		},
	},
}

func adminPrototypeLoginCMD(c *cli.Context) error {
	stdin := int(os.Stdin.Fd())
	if !term.IsTerminal(stdin) {
		return errors.New("this needs a terminal, so the password can be hidden")
	}

	fmt.Print("New username for the prototype page: ")
	username, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read username: %w", err)
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return errors.New("the username can't be empty")
	}

	fmt.Print("New password, at least 12 characters (hidden while you type): ")
	password, err := term.ReadPassword(stdin)
	fmt.Println()
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}
	if utf8.RuneCount(password) < 12 {
		return errors.New("the password needs at least 12 characters")
	}
	fmt.Print("Same password again: ")
	repeated, err := term.ReadPassword(stdin)
	fmt.Println()
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}
	if !bytes.Equal(password, repeated) {
		return errors.New("the passwords aren't the same")
	}

	hash, err := bcrypt.GenerateFromPassword(password, 12)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return errors.New("the password is too long, use at most 72 characters")
	}
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	if err := config.SavePrototypeConfig(".", config.PrototypeConfig{
		Username:     username,
		PasswordHash: string(hash),
	}); err != nil {
		return err
	}

	fmt.Println("Saved. It works right away, no restart needed.")
	return nil
}

func adminImpersonateCMD(c *cli.Context) error {
	cfg, err := config.LoadConfig(".")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	logging.SetupLogger(cfg.Logging)

	pg, err := postgres.New(postgres.BuildConnectionDSN(cfg.Database.Postgres), 1)
	if err != nil {
		slog.Error(
			"Failed to create postgres client",
			slog.String("error", err.Error()),
		)
		return fmt.Errorf("failed to create postgres client: %w", err)
	}

	sessionManager := session.NewSessionManager(session.SessionManagerConfig{}, pg, pg)

	key, _, err := sessionManager.CreateSession(context.Background(), c.String("user_id"))
	if err != nil {
		slog.Error(
			"Failed to create session",
			slog.String("error", err.Error()),
			slog.String("user_id", c.String("user_id")),
		)
		return fmt.Errorf("failed to create session: %w", err)
	}

	fmt.Println(key)
	return nil
}
