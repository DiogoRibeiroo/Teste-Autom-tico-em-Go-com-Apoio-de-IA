package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// CountWords conta a frequência das palavras em text.
//
// Regras:
//   - as palavras são convertidas para minúsculas;
//   - pontuação simples é removida (só letras e dígitos formam palavra);
//   - palavras com menos de 3 caracteres são ignoradas;
//   - retorna um map[string]int com palavra -> número de ocorrências.
func CountWords(text string) map[string]int {
	counts := make(map[string]int)

	// FieldsFunc trata QUALQUER caractere que não seja letra ou dígito como
	// separador. Assim, a pontuação em qualquer posição — inclusive sem espaço
	// depois, como em "fim.Comeco" — separa as palavras corretamente, em vez
	// de fundi-las. Cada token já sai contendo apenas letras/dígitos.
	isSeparator := func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}

	for _, token := range strings.FieldsFunc(text, isSeparator) {
		word := strings.ToLower(token)

		// Filtro de comprimento contando runes (não bytes), para que acentos
		// não distorçam a contagem: "pé" tem 3 bytes, mas apenas 2 caracteres.
		if utf8.RuneCountInString(word) < 3 {
			continue
		}

		counts[word]++
	}

	return counts
}

func main() {
	text := "O rato roeu a roupa do Rei de Roma. O RATO, sim, o rato!"

	result := CountWords(text)

	for word, n := range result {
		fmt.Printf("%q: %d\n", word, n)
	}
}
