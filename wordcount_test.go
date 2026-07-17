package main

import (
	"reflect"
	"testing"
)

// TestCountWords é o teste de integração principal: um único texto que
// exercita, ao mesmo tempo, caixa, pontuação, acentos, comprimento e repetição.
func TestCountWords(t *testing.T) {
	input := "Casa, casa! A casa é azul.\n" +
		"Árvore; árvore? verde.\n" +
		"Go go Go. IA é útil, mas IA erra."

	expected := map[string]int{
		"casa":   3,
		"árvore": 2,
		"azul":   1,
		"verde":  1,
		"útil":   1,
		"mas":    1,
		"erra":   1,
	}

	got := CountWords(input)

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("CountWords() resultado incorreto\nesperado: %v\nobtido:   %v", expected, got)
	}
}

// TestCountWordsCasos cobre, isoladamente, cada comportamento da especificação.
// Table-driven test: quando um caso falha, o nome do subteste aponta exatamente
// qual comportamento quebrou.
func TestCountWordsCasos(t *testing.T) {
	casos := []struct {
		nome     string
		input    string
		expected map[string]int
	}{
		{
			nome:     "conversao para minusculas",
			input:    "CASA Casa caSa",
			expected: map[string]int{"casa": 3},
		},
		{
			nome:     "remocao de pontuacao",
			input:    "casa, casa! casa? casa; casa: casa.",
			expected: map[string]int{"casa": 6},
		},
		{
			nome:     "descarte de palavras curtas (1 e 2 caracteres)",
			input:    "eu vi um go ia",
			expected: map[string]int{}, // eu, vi, um, go, ia -> todas com < 3
		},
		{
			nome:     "fronteira exata: 3 caracteres eh mantida",
			input:    "sol mar céu",
			expected: map[string]int{"sol": 1, "mar": 1, "céu": 1},
		},
		{
			nome:     "acento nao infla comprimento (runes, nao bytes)",
			input:    "pé só ré", // cada uma tem 2 runes; deve ser descartada
			expected: map[string]int{},
		},
		{
			nome:     "contagem de repeticoes",
			input:    "rato rato rato roeu roeu",
			expected: map[string]int{"rato": 3, "roeu": 2},
		},
		{
			nome:     "texto vazio retorna mapa vazio (nao nil)",
			input:    "",
			expected: map[string]int{},
		},
		{
			nome:     "so pontuacao e palavras curtas",
			input:    ".,! a é go",
			expected: map[string]int{},
		},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := CountWords(c.input)

			// Garante que nunca retorna nil (regra: mapa vazio, não nil).
			if got == nil {
				t.Fatalf("CountWords(%q) retornou nil; esperava um mapa", c.input)
			}

			if !reflect.DeepEqual(got, c.expected) {
				t.Errorf("CountWords(%q)\nesperado: %v\nobtido:   %v", c.input, c.expected, got)
			}
		})
	}
}

// TestCountWordsExtra contém três casos adicionais sugeridos, cada um
// focado em um cenário diferente da especificação.
func TestCountWordsExtra(t *testing.T) {
	casos := []struct {
		nome     string
		input    string
		expected map[string]int
	}{
		// Caso 1: texto vazio (e só espaços/quebras de linha) -> mapa vazio, não nil.
		{
			nome:     "texto vazio ou apenas espacos",
			input:    "   \n\t  ",
			expected: map[string]int{},
		},
		// Caso 2: apenas palavras curtas (todas com menos de 3 caracteres,
		// misturando acentos e caixa) -> nenhuma sobrevive ao filtro.
		{
			nome:     "apenas palavras curtas",
			input:    "eu VI um pá Ré ao NO só",
			expected: map[string]int{},
		},
		// Caso 3: mesma palavra repetida com combinações variadas de
		// maiúsculas/minúsculas e pontuação -> deve ser normalizada e somada.
		{
			nome:     "repeticoes com caixa e pontuacao variadas",
			input:    "Livro, livro! LIVRO. LiVrO? (livro); Casa - CASA... casa!",
			expected: map[string]int{"livro": 5, "casa": 3},
		},
		// Caso 4 (regressão): pontuação SEM espaço depois deve separar as
		// palavras, e não fundi-las. Com strings.Fields + limpeza, "fim.Comeco"
		// viraria "fimcomeco"; com FieldsFunc, vira "fim" + "comeco".
		{
			nome:     "pontuacao sem espaco separa palavras",
			input:    "fim.Comeco casa,casa palavra1.palavra2",
			expected: map[string]int{"fim": 1, "comeco": 1, "casa": 2, "palavra1": 1, "palavra2": 1},
		},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := CountWords(c.input)

			if got == nil {
				t.Fatalf("CountWords(%q) retornou nil; esperava um mapa", c.input)
			}

			if !reflect.DeepEqual(got, c.expected) {
				t.Errorf("CountWords(%q)\nesperado: %v\nobtido:   %v", c.input, c.expected, got)
			}
		})
	}
}
