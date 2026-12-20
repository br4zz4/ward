---
title: ward set e ward check com prompt interativo mascarado e aviso de sobrescrita
status: proposed
created: 2026-12-20
updated: 2026-12-20
owner: "@oporpino"
certainty: high
---

# ward set interativo: prompt mascarado e aviso de sobrescrita

> **TLDR**: `ward set <scope>` e `ward check <scope>` sem valor, com stdin em terminal, abrem um prompt que mostra `*` e a contagem de caracteres enquanto o usuário digita; e `ward set` passa a avisar quando sobrescreve um segredo existente, mostrando o valor anterior mascarado.

# what

    Como usuário do ward no terminal, quero digitar ou colar o valor de um segredo num prompt
    mascarado (vendo `*` e quantos caracteres entraram) e ser avisado quando sobrescrevo um
    valor existente, para não deixar o segredo no histórico do shell nem sobrescrever às cegas.

## Prompt interativo (novo value source)

Abre quando **não há valor** e o **stdin é um terminal**:

| Invocação | Prompt? |
|---|---|
| `ward set <scope>` | sim |
| `ward set --vault <v> --secret <s>` / `ward set -s <scope>` (zero posicionais) | sim |
| `ward set --literal <scope>` | sim (o texto digitado já é sempre literal) |
| `ward check <scope>` / `ward check --vault <v> --secret <s>` | sim |
| `ward set <scope> --from <src>` | nunca (comportamento atual) |
| qualquer um acima sem TTY no stdin (pipe, CI, agente) | não: erro `no value given and stdin is not a terminal — pass a value, @file or -`, nada é gravado (`set` exit 1, `check` exit 2) |

**Validação antes do prompt (só no modo prompt).** Toda validação que não depende do valor roda antes de pedir o valor, para o usuário nunca digitar um segredo e só então ver um erro:

- `set`: scope válido, vault existe, profundidade de folha (`requireLeafDepth`), conflito de arquivos (path definido em mais de um arquivo), path que é grupo;
- `check`: scope presente, vault existe, segredo existe e é folha (`lookupLeaf`).

Nos modos argumento, `@file` e `-` a ordem atual não muda.

**Layout** (tudo no stderr; stdout intocado). Rótulo numa linha própria e a linha de entrada redesenhada a cada tecla com `\r\x1b[K`, para nunca quebrar linha mesmo com scope longo:

```
  value for myapp:secrets.core.code.staging.RESEND_API_KEY
  > ************ (12 chars)
```

- um `*` por caractere (rune), **no máximo 32**; acima disso, 32 `*` seguidos de `…`; o contador `(N chars)` é sempre exato (runes);
- com 0 caracteres: `  >  (0 chars)`.

**Teclas:**

| Entrada | Efeito |
|---|---|
| caractere imprimível (inclui espaço e UTF-8 multibyte) | acrescenta |
| Backspace (`0x7f` ou `0x08`) | remove a última rune inteira (nunca um byte solto) |
| Ctrl+U (`0x15`) | limpa a linha |
| Enter (`\r` ou `\n`), inclusive o primeiro `\n` de um texto colado | confirma; o resto do texto colado é descartado |
| Ctrl+C (`0x03`) | aborta |
| Ctrl+D (`0x04`) com linha vazia | aborta; com texto, ignorado |
| EOF do stdin antes do Enter | aborta |
| Tab, outros controles `< 0x20`, sequências de escape (`ESC [ … <final 0x40–0x7e>`, inclusive setas e marcadores de bracketed paste `ESC[200~`/`ESC[201~`) | ignorados |

Regras do valor confirmado: espaços no início/fim preservados; vazio → erro `value is empty`; mais de 1 MiB (1048576 bytes) → erro de limite; UTF-8 inválido → erro de UTF-8 (mesmas mensagens de `readSetValue`). Em qualquer erro, nada é gravado.

**Abortar:** restaura o terminal, imprime `  ✗ aborted` no stderr, **exit 130**, nada é gravado (em `set` e `check`). O terminal é **sempre** restaurado ao modo original ao sair do prompt (confirmação, aborto ou erro).

**Sucesso:** `set` imprime `✓ set <scope> (from prompt)`; `check` imprime `match`/`differs` no stdout como hoje.

## Aviso de sobrescrita no `ward set`

Quando o segredo já existe (a folha está definida no arquivo-alvo, ou seja, `created == false` e a folha existe), `set` avisa no stderr, mostrando o valor **anterior** com `displayValue` (mesma máscara do `tree`/`get`: respeita AI mode strict → `<sensitive>`, masked e não-AI → `maskValue`):

- **modo prompt**, antes do rótulo do prompt:
  `  ! <scope> already set: tok_…a9f2 (51 chars) — will be overwritten`
  e depois de gravar **não** repete o aviso;
- **valor por argumento, `@file`, `-` ou `--from`**, depois de gravar e antes da linha `✓ set`:
  `  ! <scope> overwritten (was: tok_…a9f2 (51 chars))`

`<scope>` é `sc.FullPath()` (o mesmo da linha `✓ set`). O aviso aparece mesmo quando o valor novo é igual ao anterior. Segredo novo (arquivo criado ou folha ausente) → sem aviso. Valor anterior com menos de 8 caracteres → `… (N chars)`; multilinha → `<sensitive>`. `ward check` nunca mostra esse aviso.

## out of scope

- Valor multilinha no prompt (PEM, JSON): continua sendo via `@file`.
- Edição no meio da linha (setas, Home/End, Ctrl+W), histórico, confirmação em dobro.
- Prompt em outros comandos (`new`, `import`, `override`, …).
- Pedir confirmação antes de sobrescrever (o aviso é informativo, não bloqueia).
- Tratamento de sinais além do Ctrl+C lido em modo raw (SIGTERM/SIGHUP no meio do prompt).
- Windows.

## acceptance criteria

    Cenário: set interativo grava o valor digitado
      Dado o vault "app" sem a chave main.new
      E o stdin é um terminal
      Quando rodo `ward set app:main.new` e digito "abc" e Enter
      Então o exit é 0
      E o stderr mostra "value for app:main.new" e "> *** (3 chars)"
      E o stderr contém "✓ set app:main.new (from prompt)"
      E `ward get app:main.new` retorna "abc"
      E o stdout não contém "abc"

    Cenário: prompt com flags de escopo e com --literal
      Dado o stdin é um terminal
      Quando rodo `ward set --vault app --secret main.new` e digito "v1" e Enter
      Então o valor gravado é "v1"
      E `ward set --literal app:main.x` com "@/etc/hosts" e Enter grava "@/etc/hosts" sem ler /etc/hosts
      E `ward set app:main.y` com "-" e Enter grava "-"

    Cenário: render com teto de 32 asteriscos
      Quando digito 40 caracteres no prompt
      Então a linha de entrada mostra 32 "*" seguidos de "…" e "(40 chars)"

    Cenário: backspace remove uma rune inteira
      Quando digito "aé" e Backspace e Enter
      Então o valor gravado é "a" e o contador passou por "(2 chars)" e "(1 chars)"

    Cenário: Ctrl+U limpa a linha
      Quando digito "xyz", Ctrl+U, "ok" e Enter
      Então o valor gravado é "ok"

    Cenário: texto colado com quebra de linha
      Quando colo "abc\ndef"
      Então o valor gravado é "abc"

    Cenário: teclas ignoradas
      Quando envio "ab", seta para a esquerda (ESC [ D), Tab, "c", "ESC[200~", "ESC[201~" e Enter
      Então o valor gravado é "abc"

    Cenário: espaços preservados
      Quando digito "  pad  " e Enter
      Então o valor gravado é "  pad  "

    Cenário alternativo: Ctrl+C aborta
      Dado o vault "app" com main.token = "tok_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789abcdefXa9f2"
      Quando rodo `ward set app:main.token`, digito "xx" e Ctrl+C
      Então o exit é 130, o stderr contém "aborted"
      E o .ward não foi alterado
      E o estado do terminal após o exit é igual ao de antes

    Cenário alternativo: Ctrl+D com linha vazia aborta
      Quando rodo `ward set app:main.new` e envio Ctrl+D
      Então o exit é 130 e nada é gravado

    Cenário alternativo: Enter com valor vazio
      Quando rodo `ward set app:main.new` e envio só Enter
      Então o exit é 1, o stderr contém "value is empty" e nada é gravado

    Cenário alternativo: sem TTY
      Dado o stdin não é um terminal (pipe vazio)
      Quando rodo `ward set app:main.new`
      Então o exit é 1, o stderr contém "no value given and stdin is not a terminal" e nada é gravado
      E `ward check app:main.token` nas mesmas condições sai com exit 2 e a mesma mensagem

    Cenário alternativo: validação antes do prompt
      Dado o stdin é um terminal
      Quando rodo `ward set unknown:main.k`
      Então o exit é diferente de 0 com o erro de vault inexistente
      E o stderr não contém "value for"
      E o mesmo vale para um path que é grupo (`ward set app:main.db`), um path ambíguo entre dois arquivos e um path sem profundidade de folha

    Cenário: aviso antes do prompt quando o segredo existe
      Dado o vault "app" com main.token = "tok_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789abcdefXa9f2"
      Quando rodo `ward set app:main.token` com TTY e digito "novo" e Enter
      Então o stderr contém "! app:main.token already set: tok_…a9f2 (51 chars) — will be overwritten" antes de "value for"
      E o stderr não contém "overwritten (was:"
      E o valor gravado é "novo"

    Cenário: aviso de sobrescrita com valor por argumento
      Dado o vault "app" com main.token = "tok_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789abcdefXa9f2"
      Quando rodo `ward set app:main.token novo`
      Então o exit é 0
      E o stderr contém "! app:main.token overwritten (was: tok_…a9f2 (51 chars))" antes de "✓ set"

    Cenário: aviso de sobrescrita com @file, - e --from
      Dado o vault "app" com main.token existente
      Quando rodo `ward set app:main.token @<arquivo>`, `printf 'x' | ward set app:main.token -` e `ward set app:main.token --from app:main.other`
      Então cada um imprime "overwritten (was: " com o valor anterior mascarado

    Cenário: aviso mesmo com valor igual
      Dado main.token = "same-value-123"
      Quando rodo `ward set app:main.token same-value-123`
      Então o stderr contém "overwritten (was: "

    Cenário: segredo novo não avisa
      Quando rodo `ward set app:main.brand-new v`
      Então o stderr não contém "overwritten" nem "already set"

    Cenário: máscara do valor anterior respeita tamanho, multilinha e AI mode
      Dado main.short = "abc12", main.pem multilinha e main.token longo
      Quando sobrescrevo cada um por argumento
      Então o aviso mostra "(was: … (5 chars))", "(was: <sensitive>)" e "(was: tok_…a9f2 (51 chars))"
      E com WARD_AI_MODE=strict o aviso de main.token mostra "(was: <sensitive>)"

    Cenário: check interativo
      Dado o vault "app" com main.token = "tok_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789abcdefXa9f2"
      E o stdin é um terminal
      Quando rodo `ward check app:main.token` e digito o valor correto e Enter
      Então o stdout é "match", o exit é 0 e o stderr não contém "already set"
      E com um valor diferente o stdout é "differs" e o exit é 1

    Cenário alternativo: check interativo valida antes e aborta com 130
      Quando rodo `ward check app:main.missing` com TTY
      Então o exit é 2 e o stderr não contém "value for"
      E `ward check app:main.token` com Ctrl+C sai com exit 130 e nada no stdout

    Cenário: --from não abre prompt
      Quando rodo `ward set other:main.k --from app:main.k` com TTY
      Então o stderr não contém "value for" e o comportamento é o atual

    Cenário: plataforma
      Dado macOS ou Linux
      Então todos os cenários acima passam nos dois sistemas (modo raw via golang.org/x/term, pty via github.com/creack/pty)

# why

Hoje a única forma de passar um segredo digitado é como argumento (`ward set <scope> <valor>`), que fica no histórico do shell e aparece no `ps`; as alternativas `@file` e `-` exigem criar um arquivo temporário ou usar `pbpaste |`. Um prompt mascarado é o caminho mais natural e seguro para colar uma API key, e mostrar `*` com a contagem dá a confirmação visual de que o valor entrou inteiro (sem cortar um caractere no paste). O mesmo vale para `ward check`, que existe justamente para conferir um segredo sem expô-lo.

Além disso, `ward set` sobrescreve um segredo existente em silêncio. Sem aviso, um `set` no scope errado (ex.: `production` em vez de `staging`) destrói um valor sem que o usuário perceba. Mostrar o valor anterior mascarado torna a sobrescrita visível e identificável sem revelar o segredo.

Versão: **minor** (funcionalidade nova, sem quebra de compatibilidade: o único comportamento que muda é `set`/`check` sem valor, que hoje é erro de uso, e a linha extra de aviso no stderr).

# how

Feature flag: **não**. Mudança aditiva: o prompt só existe onde hoje há erro de uso, e o aviso é uma linha informativa no stderr.

Telas: **sem telas** (CLI). Staging: `staging: none` (sem staging declarado no `AGENTS.md` do repo).

Sem serviço com porta: os slots só controlam o teto de 10 worktrees ativas.

## seams

```go
// internal/secrets/tree.go
// Leaf returns the value of the leaf at dotPath and true, or "" and false when
// dotPath is missing or is a group. Non-string scalars are rendered with fmt.Sprint.
func (t *Tree) Leaf(dotPath string) (string, bool)

// internal/cmd/overwrite.go
// overwriteBeforeNotice: "  ! <scope> already set: <displayValue(old)> — will be overwritten\n"
func overwriteBeforeNotice(scope, old string) string
// overwriteAfterNotice:  "  ! <scope> overwritten (was: <displayValue(old)>)\n"
func overwriteAfterNotice(scope, old string) string

// internal/cmd/prompt.go
const promptMaxStars = 32
const exitPromptAborted = 130
var errPromptAborted = errors.New("aborted")
var errNoValueNoTTY = errors.New("no value given and stdin is not a terminal — pass a value, @file or -")

// renderPromptLine returns "\r\x1b[K  > " + min(n,32) "*" + ("…" if n > 32) + " (" + n + " chars)".
func renderPromptLine(n int) string

// readMaskedValue writes "  value for <scope>\n" to out, then reads in byte by
// byte applying the key table, redrawing with renderPromptLine after every
// change; on confirm writes "\r\n" and returns the value validated by
// validateSetValue. Returns errPromptAborted on Ctrl+C, Ctrl+D on an empty line
// or EOF before Enter.
func readMaskedValue(in io.Reader, out io.Writer, scope string) (string, error)

// promptValue puts os.Stdin in raw mode (term.MakeRaw), calls readMaskedValue
// with os.Stdin/os.Stderr and always restores the terminal before returning.
var promptValue = func(scope string) (string, error)

var stdinIsTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// internal/cmd/set_value.go
// validateSetValue applies the size (1 MiB), empty and UTF-8 rules shared by
// readSetValue and the prompt (no newline trimming).
func validateSetValue(data []byte) (string, error)
```

```
CLI (stderr, stdout intocado):
  ward set <scope>                       → prompt (TTY) | errNoValueNoTTY exit 1
  ward set --vault v --secret s          → prompt (TTY)
  ward check <scope>                     → prompt (TTY) | errNoValueNoTTY exit 2
  aborto                                 → "  ✗ aborted", exit 130
  sucesso set via prompt                 → "✓ set <scope> (from prompt)"
  set sobre segredo existente            → overwriteBeforeNotice (prompt) | overwriteAfterNotice (demais)
```

## PR 1 — aviso de sobrescrita no `ward set` (branch: `feat/set-prompt-1`, base: `main`)

**Entrega:** `Tree.Leaf`, `overwriteBeforeNotice`/`overwriteAfterNotice` e o aviso pós-gravação no `set` atual (argumento, `@file`, `-`, `--from`). `overwriteBeforeNotice` já entra pronto e testado, e é usado no PR 2.
**Pronto para prod:** `set` continua gravando igual; só ganha uma linha no stderr quando sobrescreve.

### Stub (builder)
**Arquivos:** Modify `internal/secrets/tree.go` (assinatura `Leaf` retornando `"", false`); Create `internal/cmd/overwrite.go` (as duas funções retornando `""`).
**Commit:** `feat: stub overwrite notice seams`

### Worktree `set-prompt-1-red` (tester, slot 2)
**Cenários:** "aviso de sobrescrita com valor por argumento", "aviso de sobrescrita com @file, - e --from", "aviso mesmo com valor igual", "segredo novo não avisa", "máscara do valor anterior respeita tamanho, multilinha e AI mode".
**Arquivos:** Create `internal/secrets/tree_leaf_test.go` (folha string, folha numérica, grupo, ausente, path aninhado); Create `internal/cmd/overwrite_test.go` (formatos exatos das duas linhas com `StripANSI`, máscara curta/multilinha/longa, AI mode strict via `WARD_AI_MODE=strict`); Create `test/e2e/set/overwrite_test.go` (binário real para cada cenário acima; ordem "overwritten" antes de "✓ set").
**Valida:** `go test ./internal/secrets ./internal/cmd -run 'TestTreeLeaf|TestOverwrite' && go test -tags e2e ./test/e2e/set/... -run Overwrite` falham por comportamento ausente.

### Worktree `set-prompt-1-leaf` (junior, slot 3)
**Arquivos:** `internal/secrets/tree.go`
**Entrega:** `Tree.Leaf` usando `walkToParent(dotPath, false)`; folha não-grupo → `fmt.Sprint(v), true`; grupo ou ausente → `"", false`.

### Worktree `set-prompt-1-notice` (pleno, slot 4)
**Arquivos:** `internal/cmd/overwrite.go`, `internal/cmd/set.go`
**Entrega:** as duas funções de aviso (cores no padrão de `reportSet`: `!` em `clrYellow`, valor via `displayValue`); em `set.go`, depois de carregar a `tree` do `targetPath` e antes de `tree.Set`, captura `old, existed := tree.Leaf(dotPath)`; depois de `ed.save`, se `existed`, imprime `overwriteAfterNotice(sc.FullPath(), old)` no stderr antes de `reportSet`.

### Ponto de encontro (builder, slot 1)
Merge das worktrees, green, `go vet ./...`, `gofmt -l .` vazio, PR.
**Valida:** `go test ./internal/secrets ./internal/cmd -run 'TestTreeLeaf|TestOverwrite|TestSet' && go test -tags e2e ./test/e2e/set/...`

## PR 2 — prompt interativo em `ward set` e `ward check` (branch: `feat/set-prompt-2`, base: `feat/set-prompt-1`)

**Entrega:** prompt mascarado, validação antes do prompt, aviso pré-prompt no `set`, prompt no `check`, docs.
**Pronto para prod:** só muda invocações sem valor (hoje erro de uso); os demais modos seguem iguais.

### Stub (builder)
**Arquivos:** Create `internal/cmd/prompt.go` (constantes, erros, `renderPromptLine`/`readMaskedValue` retornando zero, `promptValue`, `stdinIsTerminal`); Modify `internal/cmd/set_value.go` (`validateSetValue` stub); Modify `go.mod`/`go.sum` (`go get github.com/creack/pty@latest`, usado só em `test/e2e`).
**Commit:** `feat: stub interactive prompt seams`

### Worktree `set-prompt-2-red` (tester, slot 6)
**Cenários:** todos os demais do `acceptance criteria` (prompt, teclas, aborto, vazio, sem TTY, validação antes, aviso pré-prompt, check interativo, `--from` sem prompt, plataforma).
**Arquivos:**
- Create `internal/cmd/prompt_test.go`: `readMaskedValue` com `bytes.Reader` scriptado e `bytes.Buffer` de saída, table-driven por tecla da tabela (inclui rune multibyte, 40 chars, ESC sequences, bracketed paste, `\n` colado, EOF, Ctrl+D com/sem texto, 1 MiB + 1, UTF-8 inválido); `renderPromptLine` para 0, 3, 32, 40.
- Modify `internal/cmd/set_value_test.go`: `validateSetValue` (vazio, limite, UTF-8) e `readSetValue` inalterado.
- Modify `test/e2e/testutil/testutil.go`: helper `RunWithPTY(t, bin, dir string, input []byte, args ...string) (output string, code int, stateEqual bool)` com `creack/pty` (stdin/stdout/stderr no pty, `WARD_AI_MODE=0`, compara `term.GetState` do tty antes e depois).
- Create `test/e2e/set/prompt_test.go` e `test/e2e/check/prompt_test.go`: cenários e2e com TTY real; sem TTY via `RunWithStdinFull` com input vazio.
**Valida:** `go test ./internal/cmd -run 'TestReadMaskedValue|TestRenderPromptLine|TestValidateSetValue' && go test -tags e2e ./test/e2e/set/... ./test/e2e/check/... -run Prompt` falham por comportamento ausente.

### Worktree `set-prompt-2-prompt` (senior, slot 7)
**Arquivos:** `internal/cmd/prompt.go`, `internal/cmd/set_value.go`
**Entrega:** máquina de estados byte a byte de `readMaskedValue` (tabela de teclas, ESC `[` params até byte final `0x40–0x7e`, backspace por `utf8.DecodeLastRune`, contador `utf8.RuneCount`), `renderPromptLine`, `promptValue` com `term.MakeRaw` + `defer term.Restore` (restaura em confirmação, aborto e erro); `validateSetValue` extraída de `readSetValue` (que passa a chamá-la depois de remover a quebra final).

### Worktree `set-prompt-2-wire` (pleno, slot 8)
**Arquivos:** `internal/cmd/set.go`, `internal/cmd/check.go`
**Entrega:**
- `splitSetArgs`/`splitCheckArgs` retornam `hasValue bool` (flags de escopo com 0 args, ou 1 posicional sem flags → `false`; 0 posicionais sem flags continua erro de uso).
- Sem valor: `!stdinIsTerminal()` → `fatal(errNoValueNoTTY)` antes de qualquer leitura de vault.
- `set` em modo prompt: roda `resolveScopeArg`, `requireLeafDepth`, `vaultForScope`, `abortOnAmbiguity`, `setPathIsGroup`, `resolveSetTarget`, carrega a `tree`; se `tree.Leaf` existe imprime `overwriteBeforeNotice`; chama `promptValue(sc.FullPath())`; `errPromptAborted` → `  ✗ aborted` e `os.Exit(exitPromptAborted)`; outro erro → `fatal`; grava, **sem** `overwriteAfterNotice`, `reportSet(..., "prompt")`.
- `check` em modo prompt: valida scope/vault, `MergeScoped` e `lookupLeaf` antes de `promptValue`; aborto → exit 130; compara como hoje.
- `Use`/`Long` de `set` e `check` documentam o prompt (`set [scope] [value|@file|-]`).

### Ponto de encontro (builder, slot 5)
Merge das worktrees (o pleno rebaseia sobre `feat/set-prompt-1` se o PR 1 mudar `set.go`), green, `go vet ./...`, `gofmt -l .` vazio, docs, PR.
**Docs:** `README.md` — em `### ward set <scope> <value>` uma subseção `#### Interactive prompt` (quando abre, layout, teclas, exit 130, validação antes) e o aviso de sobrescrita na lista de bullets; em `### ward check` uma linha sobre o prompt; `docs/CONTEXT.md` já atualizado nesta spec (Value source inclui o prompt).
**Valida:** `go test ./internal/cmd -run 'TestReadMaskedValue|TestRenderPromptLine|TestValidateSetValue|TestSet|TestCheck|TestResolveSetValue' && go test -tags e2e ./test/e2e/set/... ./test/e2e/check/...` (local no macOS; CI no Linux).

### Release (builder, após o merge do PR 2)
Tag anotada da próxima **minor** em `origin/main`: hoje `v0.11.1` → `v0.12.0` (confirme com `git describe --tags --abbrev=0 origin/main`; se já houver `v0.12.x`, suba para a minor seguinte), mensagem `interactive prompt for set/check and overwrite notice`, push da tag (o `release.yml` publica) e `mise use -g ward@<versão>`.

## SEQUENCE
1. #<pr1> — aviso de sobrescrita no ward set
2. #<pr2> — prompt interativo em ward set e ward check
Merge in this order: #<pr1> #<pr2>

# definition of done

- [ ] Todo cenário de "acceptance criteria" foi validado (automatizado ou verificado com comando exato)
- [ ] Testes automáticos passando — testes do diff e lint (`go vet ./...`, `gofmt -l .` vazio) locais verdes e CI do PR verde (a suíte completa roda só no CI, nunca local)
- [ ] Toda task do "how" executada
- [ ] Documentação atualizada (README `ward set`/`ward check` + `docs/CONTEXT.md`)
- [ ] Staging: `staging: none` (sem staging declarado no `AGENTS.md` do repo)
- [ ] Cada PR da sequência validado isoladamente (build e testes verdes sem os PRs seguintes)
- [ ] Último PR liga a funcionalidade e remove código temporário (stubs substituídos, nenhum `return ""` de stub restante)
- [ ] `Tree.Leaf` cobre folha string, numérica, grupo, ausente (unit)
- [ ] `set` por argumento sobre segredo existente imprime `! <scope> overwritten (was: tok_…a9f2 (51 chars))` antes de `✓ set` (e2e)
- [ ] Aviso pós-gravação também com `@file`, `-` e `--from` (e2e)
- [ ] Aviso aparece com valor igual; não aparece em segredo novo (e2e)
- [ ] Máscara do valor anterior: curto `… (5 chars)`, multilinha `<sensitive>`, AI strict `<sensitive>` (unit)
- [ ] `ward set app:main.new` com TTY grava o valor digitado, mostra `> *** (3 chars)` e `(from prompt)`, stdout sem o valor (e2e pty)
- [ ] Prompt com `--vault/--secret` e com `--literal`; `@...` e `-` digitados gravados literalmente (e2e pty)
- [ ] Render: teto de 32 `*` + `…` com contador exato; 0 chars (unit)
- [ ] Backspace remove rune multibyte; Ctrl+U limpa; `\n` colado confirma; ESC/setas/Tab/bracketed paste ignorados; espaços preservados (unit + e2e pty)
- [ ] Ctrl+C e Ctrl+D vazio abortam com exit 130, `aborted`, nada gravado e estado do terminal restaurado (e2e pty com comparação de `term.GetState`)
- [ ] Enter vazio → `value is empty`, exit 1; > 1 MiB e UTF-8 inválido → erro (unit)
- [ ] Sem TTY: `set` exit 1 e `check` exit 2 com `no value given and stdin is not a terminal`, nada gravado (e2e)
- [ ] Validação antes do prompt: vault inexistente, grupo, ambíguo e sem profundidade falham sem mostrar `value for` (e2e pty)
- [ ] Prompt sobre segredo existente mostra `already set: … — will be overwritten` antes de `value for` e não repete `overwritten (was:` (e2e pty)
- [ ] `check` interativo: `match` exit 0, `differs` exit 1, sem aviso de sobrescrita; segredo ausente exit 2 sem prompt; Ctrl+C exit 130 (e2e pty)
- [ ] `--from` com TTY nunca abre prompt (e2e)
- [ ] Testes e2e com pty verdes no macOS (local, testes do diff) e no Linux (CI)
- [ ] Release minor publicado (tag em `origin/main`) e instalado com `mise use -g ward@<versão>`
- [ ] Banner `FINISHED` e linha de status 🟢 como última saída (`Fechamento do turno` do `AGENTS.md` global), só com todos os itens acima marcados

## documentation

- `README.md` — `ward set`: subseção `#### Interactive prompt` e bullet do aviso de sobrescrita; `ward check`: prompt.
- `docs/CONTEXT.md` — termo **Value source** inclui o interactive prompt (feito junto com esta spec).
