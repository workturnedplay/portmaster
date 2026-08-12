#!/bin/bash

#it's assumed you're in Git-Bash and in current repo root dir

set -e
pushd ./cmds/portmaster-core
#time CGO_ENABLED=0 go build -mod=vendor -o portmaster-core.exe .
time ./build
popd
real="$(realpath ./cmds/portmaster-core/portmaster-core.exe)"
echo "done, you should copy the newly compiled $real over the original(which is in C:\\Program Files\\Portmaster\\portmaster-core.exe) but after you Shutdown portmaster from the UI/systray, or stop the service (same thing)"
echo "paste-able cmd:"
echo "cp -i -- "$real" '/c/Program Files/Portmaster/portmaster-core.exe'"
echo "You can use something like this as DNS in portmaster if you have dnsbollocks listening: doh://127.2.3.4/dns-query?verify=127.2.3.4&blockedif=empty&insecure=true"
