# Esteira

Extensão do [lich](https://github.com/lichdotdev/lich) para orquestrar demandas por etapas. A lateral lista as
demandas que um comando devolve; **iniciar** abre uma worktree e uma sessão para a demanda, e o quadro manda a essa
sessão o prompt de cada etapa, em ordem. A sessão encerra a etapa gravando `concluido` no arquivo `.esteira` da
worktree; sem isso, o card fica marcado como aguardando você. Arrastar o card entre colunas força a etapa.

## Configuração

`config.json` no diretório de dados da extensão (`~/.config/lich/extension-data/esteira/`):

```json
{
  "esteiras": [
    {
      "projeto": "meu-projeto",
      "fonte": "comando que imprime [{\"id\": \"X-1\", \"titulo\": \"...\"}]",
      "worktree": "feat/{id}",
      "etapas": [
        { "nome": "Planejar", "limite": 1, "prompt": "Planeje o card {id} ({titulo}) ..." },
        { "nome": "Desenvolver", "prompt": "..." }
      ]
    }
  ]
}
```

- `projeto`: nome do projeto no lich.
- `fonte`: roda em `sh -c`; `exemplos/youtrack.sh` lê uma busca do YouTrack com `YOUTRACK_TOKEN`.
- `grupos` (opcional): comando que imprime `[{"nome", "periodo"}]`, as opções do menu de grupos da lateral na ordem
  dada; `exemplos/youtrack-sprints.sh` lista as sprints não arquivadas de um board. Sem ele, o menu mostra os grupos das
  demandas.
- `worktree` e `prompt` aceitam `{id}` e `{titulo}`.
- `limite`: quantos cards a etapa roda ao mesmo tempo; os demais esperam a vez. Sem limite, `0`.

O estado dos cards fica em `state.json`, no mesmo diretório.

## Desenvolver

```sh
go build -o esteira .
ln -s "$PWD" ~/.config/lich/extensions/esteira
```

Reinicie o lich depois de cada build.
