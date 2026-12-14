#!/bin/sh
# Detalhe de uma issue do YouTrack para a tela do card da Esteira. Imprime:
#   {"titulo","descricao","url","campos":[{nome,valor}],"comentarios":[{autor,data,texto}],
#    "anexos":[{nome,url,imagem}]}
# "imagem" é o caminho local de uma cópia da imagem (vazio para o que não é imagem). Imagem
# acima de LIMITE bytes vem pela miniatura que o YouTrack gera, para a tela não passar do teto
# que o lich aceita por mensagem.
# Uso: youtrack-detalhe.sh <url-base> <id> <diretorio-de-cache>
# Lê o token de YOUTRACK_TOKEN.
set -eu
base=$1 id=$2 cache=$3/$2
LIMITE=400000
mkdir -p "$cache"
auth="Authorization: Bearer ${YOUTRACK_TOKEN}"
json=$(curl -fsS -G -H "$auth" \
	--data-urlencode 'fields=idReadable,summary,description,customFields(name,value(name,fullName,presentation)),comments(text,created,author(fullName)),attachments(id,name,mimeType,size,url,thumbnailURL)' \
	"${base}/api/issues/${id}")

# Baixa cada imagem e guarda o caminho local, um "id<TAB>caminho" por linha.
mapa=$cache/.imagens
: >"$mapa"
printf '%s' "$json" | jq -r --argjson lim "$LIMITE" \
	'.attachments[] | select(.mimeType | startswith("image/")) | [.id, (if .size > $lim then .thumbnailURL else .url end), .name] | @tsv' |
	while IFS="$(printf '\t')" read -r aid caminho nome; do
		destino=$cache/$aid-$(printf '%s' "$nome" | tr -c 'A-Za-z0-9._-' '_')
		[ -s "$destino" ] || curl -fsS -H "$auth" -o "$destino" "${base}${caminho}" || continue
		printf '%s\t%s\n' "$aid" "$destino" >>"$mapa"
	done

printf '%s' "$json" | jq --arg base "$base" --rawfile mapa "$mapa" '
	($mapa | split("\n") | map(select(. != "") | split("\t") | {(.[0]): .[1]}) | add // {}) as $local
	| {
		titulo: .summary,
		descricao: (.description // ""),
		url: "\($base)/issue/\(.idReadable)",
		campos: [.customFields[] | select(.value != null) | {nome: .name, valor: (.value
			| if type == "array" then map(.name // .fullName // .presentation) | join(", ")
			  elif type == "object" then (.name // .fullName // .presentation // "")
			  else tostring end)} | select(.valor != "")],
		comentarios: [.comments[] | {autor: (.author.fullName // ""), data: (.created / 1000 | strflocaltime("%d/%m/%Y %H:%M")), texto: (.text // "")}],
		anexos: [.attachments[] | {nome: .name, url: "\($base)\(.url)", imagem: ($local[.id] // "")}]
	}'
