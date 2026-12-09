#!/bin/sh
set -eu

exec apk add --no-cache 'cargo>=1.88' rustfmt
