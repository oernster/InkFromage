package sources

import (
	"errors"
	"testing"

	"remarkablepro-common/infrastructure/sources"
)

// Each way an address names a document leads to the document itself.
func TestWhereADocumentIsHad(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]string{
		"https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=uriserv%3AOJ.C_.2023.018.01.0018.01.ENG&toc=OJ%3AC%3A2023": office + "uriserv/OJ.C_.2023.018.01.0018.01.ENG",
		"http://data.europa.eu/eli/C/2024/1948/oj":                             office + "oj/C_202401948",
		"http://data.europa.eu/eli/reg_impl/2024/123/oj":                       office + "oj/L_202400123",
		"https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=OJ:C_202401948":   office + "oj/C_202401948",
		"https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:32012R1151": office + "celex/32012R1151",
		"https://example.com/file.pdf":                                         "https://example.com/file.pdf",
		"https://example.com/%zz":                                              "https://example.com/%zz",
	} {
		if got := Published(address); got != want {
			t.Errorf("%s is had at %s, not at %s", address, got, want)
		}
	}
	if got, err := Paper("https://pmc.ncbi.nlm.nih.gov/articles/PMC123/"); err != nil || got != papers+"123" {
		t.Error(got, err)
	}
	for _, address := range []string{"https://example.com/123", "https://pmc.ncbi.nlm.nih.gov/articles/PMC"} {
		if _, err := Paper(address); !errors.Is(err, sources.ErrSource) {
			t.Errorf("%s is answered with %v", address, err)
		}
	}
}
