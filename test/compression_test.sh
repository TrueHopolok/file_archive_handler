#!/bin/bash
set -e

archive="test/test.fah"
input="test/input.bmp"
output="test/output.bmp"

printf '\n - creating test archive:\n'
rm -f $archive
go run github.com/TrueHopolok/fah/cli create $archive

printf '\n - adding entry:\n'
go run github.com/TrueHopolok/fah/cli add $archive $input --name entry

printf '\n - extracting entry:\n'
rm -f $output
go run github.com/TrueHopolok/fah/cli extract $archive entry $output

printf '\n - comparing results:\n'
cmp $input $output