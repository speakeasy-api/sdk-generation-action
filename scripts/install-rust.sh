#!/bin/sh
set -eu

exec apk add --no-cache 'cargo>=1.85' rustfmt
