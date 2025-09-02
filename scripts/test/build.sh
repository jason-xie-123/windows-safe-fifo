#!/bin/bash

OLD_PWD=$(pwd)
SHELL_FOLDER=$(
    cd "$(dirname "$0")" || exit
    pwd
)
# shellcheck disable=SC2034
PROJECT_FOLDER=$SHELL_FOLDER/../../..
cd "$SHELL_FOLDER" >/dev/null 2>&1 || exit
# shellcheck source=/dev/null
source "$PROJECT_FOLDER/scripts/base/env.sh"
PROJECT_FOLDER=$(calc_real_path "$PROJECT_FOLDER")

cd "$SHELL_FOLDER/safe-fifo-read" || exit >/dev/null 2>&1
go mod tidy
# GOOS=windows GOARCH=arm64 go build -ldflags '-w -s' -trimpath ./
# GOOS=windows GOARCH=386 go build -ldflags '-w -s' -trimpath ./
GOOS=windows GOARCH=amd64 go build -ldflags '-w -s' -trimpath ./
cd - || exit >/dev/null 2>&1
mv "$SHELL_FOLDER/safe-fifo-read/safe-fifo-read.exe" "$SHELL_FOLDER"

cd "$SHELL_FOLDER/safe-fifo-write" || exit >/dev/null 2>&1
go mod tidy
# GOOS=windows GOARCH=arm64 go build -ldflags '-w -s' -trimpath ./
# GOOS=windows GOARCH=386 go build -ldflags '-w -s' -trimpath ./
GOOS=windows GOARCH=amd64 go build -ldflags '-w -s' -trimpath ./
cd - || exit >/dev/null 2>&1
mv "$SHELL_FOLDER/safe-fifo-write/safe-fifo-write.exe" "$SHELL_FOLDER"

cd "$OLD_PWD" || exit >/dev/null 2>&1
