# Contagem de Palavras em Go — Teste Automático com Apoio de IA

Atividade individual: construir, em Go, uma função de contagem de frequência de
palavras e validá-la com testes automáticos (`go test`), usando uma ferramenta de
IA de forma crítica ao longo do processo. O registro completo do uso da IA está
em [`PROMPT.md`](PROMPT.md).

## Descrição da atividade

Implementar a função:

```go
func CountWords(text string) map[string]int
```

que recebe um texto e retorna um mapa com a frequência de cada palavra, seguindo as
regras:

- converter as palavras para minúsculas;
- remover pontuação simples;
- ignorar palavras com menos de 3 caracteres;
- contar a frequência de cada palavra restante.

## Como executar os testes

Requer Go 1.22 ou superior. Na raiz do projeto:

```bash
go test        # execução simples
go test -v     # com a saída detalhada de cada caso
```

Para ver a função em ação com um texto de exemplo:

```bash
go run .
```

## A função `CountWords`

Arquivo: [`wordcount.go`](wordcount.go). O algoritmo é:

1. **Tokenização com `strings.FieldsFunc`** — o texto é dividido tratando qualquer
   caractere que **não** seja letra ou dígito como separador
   (`!unicode.IsLetter(r) && !unicode.IsDigit(r)`). Assim, a pontuação em qualquer
   posição já separa as palavras, inclusive quando não há espaço depois dela
   (ex.: `"fim.Comeco"` vira `"fim"` + `"comeco"`, e não `"fimcomeco"`).
2. **Normalização de caixa** — cada token é passado por `strings.ToLower`, que é
   Unicode-aware e trata acentos corretamente (`"Árvore"` → `"árvore"`).
3. **Filtro de comprimento por *runes*** — palavras com menos de 3 caracteres são
   descartadas usando `utf8.RuneCountInString`, **não** `len()`. Isso é essencial em
   português: `len("pé")` é 3 (bytes), mas a palavra tem apenas 2 *caracteres*.
   Contar bytes deixaria passar palavras curtas acentuadas por engano.
4. **Contagem** — cada palavra restante incrementa sua entrada no mapa, que é
   inicializado com `make` para nunca ser `nil`.

### Exemplo do enunciado

Entrada:

```
Casa, casa! A casa é azul.
Árvore; árvore? verde.
Go go Go. IA é útil, mas IA erra.
```

Resultado:

| palavra  | frequência |
|----------|:----------:|
| casa     | 3 |
| árvore   | 2 |
| azul     | 1 |
| verde    | 1 |
| útil     | 1 |
| mas      | 1 |
| erra     | 1 |

As palavras `a`, `é`, `go` e `ia` são ignoradas por terem menos de 3 caracteres.

## Casos de teste implementados

Arquivo: [`wordcount_test.go`](wordcount_test.go). São três funções de teste, com 12
casos no total (o mínimo obrigatório era o caso do enunciado + pelo menos 2
adicionais):

**`TestCountWords`** — teste de integração com o texto mínimo obrigatório do
enunciado, comparando o mapa completo com `reflect.DeepEqual`.

**`TestCountWordsCasos`** — 8 subcasos *table-driven*, cada um isolando um
comportamento (o nome do subteste aponta o que quebrou, se falhar):

- conversão para minúsculas (`CASA Casa caSa` → `casa: 3`);
- remoção de pontuação em várias posições;
- descarte de palavras de 1 e 2 caracteres;
- fronteira exata: palavras de 3 caracteres são mantidas (`sol`, `mar`, `céu`);
- **acento não infla o comprimento** (`pé só ré` → mapa vazio) — este caso falharia
  se a implementação usasse `len()` em bytes em vez de *runes*;
- contagem de repetições;
- texto vazio retorna mapa vazio (não `nil`);
- entrada só com pontuação e palavras curtas.

**`TestCountWordsExtra`** — 4 subcasos adicionais:

- texto só com espaços, tabs e quebras de linha → mapa vazio;
- apenas palavras curtas com acento e caixa variada → mapa vazio;
- mesma palavra repetida em muitas combinações de caixa e pontuação
  (`livro: 5`, `casa: 3`);
- **regressão**: pontuação sem espaço depois separa as palavras
  (`"fim.Comeco casa,casa"` → `fim, comeco, casa: 2`), travando a decisão de usar
  `FieldsFunc`.

## Resultado obtido ao executar `go test`

```
$ go test
PASS
ok  	wordcount	0.001s
```

Todos os 12 subtestes passam. A saída detalhada de `go test -v` está registrada em
[`PROMPT.md`](PROMPT.md).

## Limitações conhecidas

Decisões de comportamento tomadas conscientemente (fora do escopo estrito do
enunciado), levantadas na revisão final com a IA:

- **Dígitos contam como palavra**: `"casa123"` e `"100"` são preservados, pois
  `unicode.IsDigit` é aceito. O enunciado não define o tratamento de números.
- **Pontuação interna separa a palavra**: `"bem-vindo"` é tratado como duas palavras
  (`bem`, `vindo`), consequência de usar `FieldsFunc`.

## Arquivos

```
go.mod              módulo Go (wordcount, go 1.22)
wordcount.go        função CountWords + demonstração em main
wordcount_test.go   testes automáticos (go test)
README.md           este arquivo
PROMPT.md           registro do uso crítico da IA
```
