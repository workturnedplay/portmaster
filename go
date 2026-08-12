#!/bin/bash

#time CGO_ENABLED=0 go build -mod=vendor -o portmaster-core.exe .
set -e
pushd ./cmds/portmaster-core
time ./build
popd
realpath ./cmds/portmaster-core/portmaster-core.exe
echo 'done, you should copy that over the original(which is in C:\Program Files\Portmaster\portmaster-core.exe) but after you Shutdown portmaster from the UI/systray, or stop the service (same thing)'

