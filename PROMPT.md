# Registro de Uso da IA

Este arquivo documenta como a inteligência artificial foi utilizada e avaliada
criticamente durante a construção da função `CountWords` e de seus testes.

## Ferramenta e ambiente

- **Ferramenta de IA:** Claude (modelo Opus 4.8), via Claude Code.
- **Processo:** enviei à IA os prompts obrigatórios do roteiro, um a um, e avaliei
  criticamente cada resposta antes de incorporá-la — verificando se o código
  compilava, se atendia à especificação e se as sugestões faziam sentido.
- **Ambiente de execução:** Go 1.22.2 (`linux/amd64`). Todo código gerado foi
  compilado e testado de verdade com `go build`, `go vet` e `go test` — nenhum
  resultado foi inventado.
- **Módulo:** `wordcount`.

---

## Etapa 1 — Compreensão do problema

**Prompt obrigatório utilizado:**

> Quero implementar em Go uma função CountWords(text string) map[string]int. A função
> deve contar a frequência das palavras em um texto, converter palavras para
> minúsculas, remover pontuação simples e ignorar palavras com menos de 3 caracteres.
> Explique a especificação e os principais cuidados de implementação.

**Resumo da resposta da IA:** detalhou a especificação em cinco passos (tokenização,
minúsculas, remoção de pontuação, filtro de comprimento, montagem do mapa) e listou
os principais cuidados.

**Cuidados identificados (levantados pela IA e confirmados na minha verificação):**

- A ordem importa: **remover a pontuação antes** de medir o comprimento (senão `"oi!"`
  passaria no filtro de 3 caracteres e só depois viraria `"oi"`, com 2).
- **`len()` conta bytes, não caracteres.** Em português, acentos ocupam mais de um
  byte em UTF-8; o correto para o filtro de comprimento é `utf8.RuneCountInString`.
  Este foi o cuidado mais importante da atividade.
- `strings.ToLower` já é Unicode-aware (trata acentos).
- Descartar tokens que ficam vazios após a limpeza e inicializar o mapa com `make`
  para nunca retornar `nil`.

**Decisões tomadas:** adotar contagem por *runes* no filtro; usar apenas o pacote
padrão (`strings`, `unicode`, `unicode/utf8`), sem dependências externas.

---

## Etapa 2 — Implementação da função

**Prompt obrigatório utilizado:**

> Implemente em Go a função CountWords(text string) map[string]int. A função deve
> converter palavras para minúsculas, remover pontuação simples, ignorar palavras com
> menos de 3 caracteres e retornar um map[string]int com a frequência das palavras.

**Resposta da IA:** gerou a função usando `strings.Fields` para tokenizar e uma
função auxiliar `normalize` que aplica `strings.ToLower` e mantém apenas letras/dígitos
(`unicode.IsLetter`/`unicode.IsDigit`), com filtro `utf8.RuneCountInString(word) < 3`.

**Minha verificação crítica (checklist do roteiro):**

| Verificação | Resultado |
|---|---|
| O código compila? | Sim — `go build ./...` e `go vet ./...` sem erros. |
| Assinatura esperada? | Sim — `func CountWords(text string) map[string]int`. |
| Normalização correta? | Sim — minúsculas + remoção de pontuação. |
| Palavras curtas ignoradas? | Sim — filtro `< 3`. |
| Acentos preservados? | Sim — usa *runes*, não bytes. |

**Erros produzidos pela IA nesta etapa:** nenhum. A IA acertou o ponto crítico
(*runes*) por conta própria.

---

## Etapa 3 — Criação do teste automático

**Prompt obrigatório utilizado:**

> Crie um teste automático em Go, usando o pacote padrão testing, para validar a
> função CountWords. O teste deve usar a seguinte entrada: [texto do enunciado].
> O resultado esperado deve ser: [casa: 3, árvore: 2, azul: 1, verde: 1, útil: 1,
> mas: 1, erra: 1]. O teste deve comparar o mapa produzido pela função com o mapa
> esperado e falhar caso haja qualquer diferença. O teste deve ser executado com go
> test.

**Teste gerado:** `TestCountWords`, comparando o mapa produzido com o esperado via
`reflect.DeepEqual` (forma idiomática — mapas não podem ser comparados com `==`).

**Resultado da execução:**

```
$ go test
PASS
ok  	wordcount	0.001s
```

**Erros encontrados / correções realizadas:** nenhum; o teste passou de primeira.

**Observação crítica:** o caso mínimo do enunciado passa tanto com
contagem por *runes* quanto por bytes (coincidência das palavras usadas). Ou seja,
este teste sozinho **não** distingue as duas implementações — o que motivou os casos
adicionais das etapas seguintes.

---

## Etapa 4 — Revisão crítica do teste

**Prompt obrigatório utilizado:**

> Revise o teste automático abaixo. Verifique se ele testa corretamente a conversão
> para minúsculas, a remoção de pontuação, o descarte de palavras com menos de 3
> caracteres, a contagem de repetições e a comparação completa entre o mapa esperado e
> o mapa produzido. [teste colado]

**Resumo da resposta da IA:** confirmou que o teste é correto e cobre os cinco
critérios, mas apontou fraquezas: (1) sendo um caso único e combinado, uma falha não
indica *qual* comportamento quebrou; (2) **o teste não pega o bug `len` vs. *runes***,
pois todas as palavras acentuadas mantidas têm 4+ caracteres; (3) faltam casos de
borda (texto vazio, retorno não-`nil`). Sugeriu um teste *table-driven*.

**Sugestões aceitas:** adoção do teste `TestCountWordsCasos` (*table-driven*), que
isola cada comportamento em subtestes nomeados, incluindo:

- o caso `"pé só ré"` (cada palavra com 2 *runes*), que **falharia** se a
  implementação contasse bytes — travando explicitamente o cuidado da Etapa 1;
- a fronteira exata de 3 caracteres mantida (`sol`, `mar`, `céu`);
- texto vazio com checagem explícita de `got == nil`.

**Sugestões rejeitadas:** nenhuma sugestão foi rejeitada nesta etapa; a crítica da IA
foi pertinente. O teste original **não** foi descartado — foi mantido como teste de
integração e complementado.

---

## Etapa 5 — Inclusão de novos casos de teste

**Prompt obrigatório utilizado:**

> Sugira mais três casos de teste para a função CountWords. Os testes devem cobrir
> situações diferentes, como texto vazio, texto contendo apenas palavras curtas e
> texto com palavras repetidas com diferentes combinações de maiúsculas, minúsculas e
> pontuação.

**Resposta da IA:** sugeriu e implementou `TestCountWordsExtra` com três casos:

1. texto só com espaços/tabs/quebras de linha → mapa vazio (não-`nil`);
2. apenas palavras curtas misturando acento e caixa (`"eu VI um pá Ré ao NO só"`);
3. `"livro"` repetido 5x e `"casa"` 3x com muitas combinações de caixa e pontuação.

**Avaliação crítica:** o caso 1 tem sobreposição conceitual com o de
texto vazio já presente no `TestCountWordsCasos`, mas usa entrada diferente (espaços e
tabs em vez de `""`) — **mantido** por exercitar `strings.FieldsFunc` com whitespace.
O caso 3 é o mais valioso (normalização + pontuação + agregação num só cenário).

Com isso, o requisito de "pelo menos 2 casos adicionais além do mínimo obrigatório"
foi superado com folga (11 casos além do mínimo, nesta etapa).

---

## Etapa 6 — Revisão final

**Prompt obrigatório utilizado:**

> Analise o código completo da função CountWords e dos testes. Verifique se os testes
> são suficientes para validar a especificação e se há algum caso importante não
> coberto. [código completo colado]

**Resumo da resposta da IA:** para o enunciado literal, a suíte é suficiente. Porém a
IA identificou comportamentos **não especificados e não travados por teste**, com
destaque para um defeito real:

- **Fusão por pontuação sem espaço (aceito como correção):** como o código removia a
  pontuação *depois* de dividir por espaços (`strings.Fields`), uma entrada como
  `"fim.Comeco"` (sem espaço após o ponto) era fundida em `"fimcomeco"`. O texto do
  enunciado nunca dispara isso porque sempre há espaço após a pontuação.
- Dígitos contam como palavra (`"100"`, `"casa123"`); pontuação interna
  (`"bem-vindo"`); underscore removido — todos comportamentos implícitos.

**Sugestões aceitas e alterações feitas:**

- **Correção do defeito de fusão:** troquei `strings.Fields` + limpeza manual por
  `strings.FieldsFunc`, tratando qualquer caractere que não seja letra/dígito como
  separador. Isso resolve a fusão de uma vez e **não altera** a saída do caso mínimo
  do enunciado (verificado). Adicionei o caso de **regressão**
  `"fim.Comeco casa,casa palavra1.palavra2"` no `TestCountWordsExtra`, que falharia na
  implementação anterior.

**Sugestões rejeitadas (decisões conscientes, registradas como limitações):**

- **Dígitos como palavra** e **pontuação interna (hífen)**: fora do escopo do
  enunciado. Optei por não adicionar regras novas para não sobre-especificar; foram
  documentadas em "Limitações conhecidas" no `README.md`.

**Limitações conhecidas:** dígitos são contados como palavras; palavras com hífen
interno (`"bem-vindo"`) são separadas em duas.

---

## Saída final dos testes

```
$ go test -v
=== RUN   TestCountWords
--- PASS: TestCountWords (0.00s)
=== RUN   TestCountWordsCasos
    --- PASS: TestCountWordsCasos/conversao_para_minusculas (0.00s)
    --- PASS: TestCountWordsCasos/remocao_de_pontuacao (0.00s)
    --- PASS: TestCountWordsCasos/descarte_de_palavras_curtas_(1_e_2_caracteres) (0.00s)
    --- PASS: TestCountWordsCasos/fronteira_exata:_3_caracteres_eh_mantida (0.00s)
    --- PASS: TestCountWordsCasos/acento_nao_infla_comprimento_(runes,_nao_bytes) (0.00s)
    --- PASS: TestCountWordsCasos/contagem_de_repeticoes (0.00s)
    --- PASS: TestCountWordsCasos/texto_vazio_retorna_mapa_vazio_(nao_nil) (0.00s)
    --- PASS: TestCountWordsCasos/so_pontuacao_e_palavras_curtas (0.00s)
--- PASS: TestCountWordsCasos (0.00s)
=== RUN   TestCountWordsExtra
    --- PASS: TestCountWordsExtra/texto_vazio_ou_apenas_espacos (0.00s)
    --- PASS: TestCountWordsExtra/apenas_palavras_curtas (0.00s)
    --- PASS: TestCountWordsExtra/repeticoes_com_caixa_e_pontuacao_variadas (0.00s)
    --- PASS: TestCountWordsExtra/pontuacao_sem_espaco_separa_palavras (0.00s)
--- PASS: TestCountWordsExtra (0.00s)
PASS
ok  	wordcount	0.001s
```

## Avaliação geral do uso da IA

A IA foi útil para acelerar a implementação e, principalmente, para a **revisão
crítica**: acertou o cuidado central (contagem por *runes*) e, na revisão final,
apontou um defeito real de fusão de palavras que o caso do enunciado escondia. Todas
as respostas foram verificadas executando o código; as sugestões foram avaliadas uma a
uma, aceitas quando melhoravam a correção e rejeitadas (com justificativa) quando
extrapolavam o escopo.
