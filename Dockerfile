FROM golang:latest AS builder
WORKDIR /root/
COPY . .

# Install NodeJS (https://github.com/nodesource/distributions#installation-instructions)
RUN apt-get update
RUN apt-get install -y ca-certificates curl gnupg build-essential
RUN curl -fsSL https://deb.nodesource.com/setup_22.x | bash -
RUN apt-get -y install nodejs

# The address the website is reached at. Links to the docs, also in
# Discord messages, need the full address.
ARG PUBLIC_URL=https://nuggetguild.com

# Build website
ENV OUTPUT=export
ENV NEXT_PUBLIC_API_PUBLIC_BASE_URL=""
ENV NEXT_PUBLIC_DOCS_LINK=${PUBLIC_URL}/docs
RUN corepack enable && cd kite-web && pnpm install --frozen-lockfile && pnpm run build && cd ..

# Build docs, served under /docs by the backend
RUN cd kite-docs && APP_BASE_URL=${PUBLIC_URL} pnpm install --frozen-lockfile && APP_BASE_URL=${PUBLIC_URL} pnpm run build && cd .. \
    && rm -rf kite-web/docs && cp -r kite-docs/build kite-web/docs

# Build backend
RUN cd kite-service && go build --tags "embedweb" && cd ..

FROM debian:stable-slim
WORKDIR /root/
COPY --from=builder /root/kite-service/kite-service .

RUN apt-get update
RUN apt-get install -y ca-certificates gnupg build-essential
# Uploaded sounds for the Play audio block are converted with ffmpeg
RUN apt-get install -y --no-install-recommends ffmpeg

EXPOSE 8080
CMD ./kite-service database migrate postgres up; exec ./kite-service server start
