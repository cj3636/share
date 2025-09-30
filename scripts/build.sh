#!/bin/bash
go clean
go generate
go build -v
./share --help && echo "Build Success!" || echo "Build Failed!"
