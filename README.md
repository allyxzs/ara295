# ARA 295 · Memória Coletiva

![Demo do ARA 295](assets/demo.gif)

<img src="assets/logo.svg" width="84" alt="Logo do ARA 295">

**Histórias orais e arquivos da comunidade — com consentimento mandando.**

O ARA 295 organiza um acervo de memória coletiva: cada história tem título,
narrador, ano, temas, duração, transcrição e o **consentimento de arquivo**
(`publico`, `restrito` à comunidade, `arquivo` somente, ou sem registro). Ele
monta a linha do tempo por década, os temas do acervo, a completude dos
metadados e os alertas que importam — a começar por: **história sem
consentimento registrado não publica**. Tudo local e privado:
`127.0.0.1:2950`, só biblioteca padrão do Go.

![Print da interface](assets/print.png)

![Gráfico da demo](assets/grafico.svg)

## O que ele faz

- **Consentimento de arquivo**: contagem por tipo, % publicável e alerta
  explícito para cada história sem registro ou restrita.
- **Linha do tempo**: histórias ordenadas por ano e agrupadas por década.
- **Acervo saudável**: temas mais frequentes, duração total de áudio, %
  transcritas e completude dos metadados (título, narrador, ano, temas,
  consentimento, transcrição).
- **Privacidade**: contatos e tokens sempre mascarados na saída.

> Ressalva honesta: consentimento aqui é um registro que você mantém — vale o
> combinado real com quem narrou, idealmente por escrito. Na dúvida, trate
> como restrito.

## Exemplo conferido (demo determinística)

```console
$ ./bin/ara295 demo
ARA 295 · Memória Coletiva — Arquivo oral do bairro — vozes da comunidade
Histórias: 9 · narradores: 9 · duração total: 274 min
Consentimento: públicas 6 · restritas 1 · só arquivo 1 · sem registro 1
Publicáveis 67% · transcritas 78% · completude do acervo 94%
Linha do tempo: 1960s:1 · 1970s:1 · 1980s:1 · 1990s:2 · 2000s:1 · 2010s:1 · 2020s:2
  ⚠ "História do sino da capela" (Padre Anselmo) está sem consentimento registrado: NÃO publicar até registrar.
```

## Como rodar

Requer Go 1.22+, zero dependências.

```bash
./bin/ara295 demo
./bin/ara295 analisar exemplo/arquivo.json
./bin/ara295 grafico > assets/grafico.svg
./bin/ara295 serve            # http://127.0.0.1:2950
make check                    # testes + diff do gráfico
```

## API JSON (local)

- `GET /api/health` → `{"ok":true,"agente":"ara295","porta":2950}`
- `GET /api/demo` → análise da demo
- `POST /api/analisar` → corpo no formato de `exemplo/arquivo.json`

## Testes

`go test ./...` — consentimento, linha do tempo, temas, mascaramento, entrada
inválida, gráfico determinístico e servidor.

## Privacidade e licença

Local/privado por desenho: nenhum dado sai da máquina. Licença MIT —
Copyright (c) 2026 allyxzs.
