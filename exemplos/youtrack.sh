#!/bin/sh
# Fonte de demandas do YouTrack: imprime [{"id","titulo","grupo"}] das issues da busca.
# Uso: youtrack.sh <url-base> "<busca>" [campo-de-grupo] [campo-do-bug]
#   ex.: youtrack.sh https://youtrack.exemplo.com "project: ABC for: me State: Open" Sprint
# O grupo é o valor do campo dado (a sprint, por exemplo), que a lateral usa como filtro.
# "destaque" marca os bugs (campo-do-bug = Bug, padrão Type), que a lateral mostra no topo em qualquer grupo.
# "pai" é o EPIC da issue, pelo link Subtask, que a lateral usa para agrupar os filhos sob ele; só conta
# pai do mesmo projeto, porque o de outro projeto (DS-, por exemplo) é a demanda de origem, não um EPIC.
# Lê o token de YOUTRACK_TOKEN.
set -eu
base=$1
busca=$2
campo=${3:-}
bug=${4:-Type}
curl -fsS -G -H "Authorization: Bearer ${YOUTRACK_TOKEN}" \
	--data-urlencode "query=${busca}" \
	--data-urlencode "fields=idReadable,summary,customFields(name,value(name)),links(direction,linkType(name),issues(idReadable,summary))" \
	--data-urlencode '$top=100' \
	"${base}/api/issues" |
	jq --arg c "$campo" --arg b "$bug" '[.[] | (.idReadable | split("-")[0]) as $proj | {
		id: .idReadable,
		titulo: .summary,
		destaque: any(.customFields[]; .name == $b and .value.name? == "Bug"),
		pai: ([.links[]? | select(.linkType.name == "Subtask" and .direction == "INWARD") | .issues[]
			| select((.idReadable | split("-")[0]) == $proj) | {id: .idReadable, titulo: .summary}][0]),
		grupo: ([.customFields[] | select(.name == $c) | .value
			| if type == "array" then map(.name) | join(", ") elif type == "object" then .name else "" end][0] // "")
	}]'
