zipit() {
  if command -v zip >/dev/null; then
    zip -j "$1" "$2"
  else
    /c/Windows/System32/tar.exe -a -c -f "$1" -C "$(dirname "$2")" "$(basename "$2")"
  fi
}

CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 \
go build -o build/cli/linux/fah       -ldflags "-X 'fah/build.ShortLogsFlag=false'" fah/cli

CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
go build -o build/cli/windows/fah.exe -ldflags "-X 'fah/build.ShortLogsFlag=false'" fah/cli

zipit build/cli/fah-cli-linux-amd64.zip   build/cli/linux/fah
zipit build/cli/fah-cli-windows-amd64.zip build/cli/windows/fah.exe