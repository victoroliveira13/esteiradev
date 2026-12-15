#!/bin/sh
# Imprime, um por linha, os ids que ganharam comentário de outra pessoa (não do dono do token) depois
# da hora dada, em milissegundos: a resposta à pergunta que a etapa publicou no card.
# Uso: youtrack-respostas.sh <url-base> <id>@<ms>...
#   ex.: youtrack-respostas.sh https://youtrack.exemplo.com ABC-1@1765800000000
# Lê o token de YOUTRACK_TOKEN.
set -eu
base=$1
shift
eu=$(curl -fsS -H "Authorization: Bearer ${YOUTRACK_TOKEN}" "${base}/api/users/me?fields=login" | jq -r .login)
for par in "$@"; do
	id=${par%@*} desde=${par#*@}
	curl -fsS -H "Authorization: Bearer ${YOUTRACK_TOKEN}" \
		"${base}/api/issues/${id}/comments?fields=created,author(login)&\$top=200" |
		jq -r --arg eu "$eu" --argjson desde "$desde" --arg id "$id" \
			'if any(.[]; .created > $desde and .author.login != $eu) then $id else empty end'
done
