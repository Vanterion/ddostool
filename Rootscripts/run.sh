#!/usr/bin/env bash
# Cr. Vanterion
cd "$(dirname "$0")"

if [ ! -x ./ddos ]; then
  exec ./install.sh
fi

if [ "$#" -gt 0 ]; then
  ./ddos "$@"
  exit $?
fi

trap ':' INT
while true; do
  ./ddos
done
