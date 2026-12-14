#!/bin/sh
# Imprime, um por linha, os ids cujo campo tem o valor dado no YouTrack.
# Uso: youtrack-encerrados.sh <url-base> <campo> <valor> <id>...
#   ex.: youtrack-encerrados.sh https://youtrack.exemplo.com State Done ABC-1 ABC-2
# Lê o token de YOUTRACK_TOKEN.
set -eu
base=$1 campo=$2 valor=$3
shift 3
for id in "$@"; do
	curl -fsS -H "Authorization: Bearer ${YOUTRACK_TOKEN}" \
		"${base}/api/issues/${id}?fields=customFields(name,value(name))" |
		jq -r --arg c "$campo" --arg v "$valor" --arg id "$id" \
			'if any(.customFields[]; .name == $c and .value.name? == $v) then $id else empty end'
done
