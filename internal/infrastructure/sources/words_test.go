package sources

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"remarkablepro-common/domain/passage"
)

// written is an article with what no sentence of it says and a sentence in a table.
const written = `<style>.a{}</style><p>Brie<span class="ext-phonos">(sound)</span> is a <b>soft</b>
cheese<sup class="reference">[1]</sup> of France.</p><table><tr><td>It is made of milk.</td></tr></table>`

// wiki is one that holds an article at revision 7.
func wiki(t *testing.T) Wiki {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("oldid") == "9" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"parse": map[string]any{"title": "Brie", "revid": 7, "text": written}})
	}))
	t.Cleanup(srv.Close)
	return Wiki{Client: srv.Client(), API: srv.URL}
}

// FR-011: a sentence has to stand word for word in its article at the revision named.
func TestASentenceIsHeldToItsRevision(t *testing.T) {
	t.Parallel()
	from := wiki(t)
	of := func(title string, revision int64, sentences ...string) error {
		return Check(context.Background(), from, map[string]passage.Passage{"brie": {Article: title, Revision: revision, Sentences: sentences}})
	}
	if err := of("Brie", 7, "Brie is a soft cheese of France.", "It is made of milk."); err != nil {
		t.Errorf("good sentences: %v", err)
	}
	for name, err := range map[string]error{
		"a changed sentence":   of("Brie", 7, "Brie is a hard cheese of France."),
		"another revision":     of("Brie", 8, "It is made of milk."),
		"another article":      of("Edam", 7, "It is made of milk."),
		"what a button says":   of("Brie", 7, "(sound)"),
		"the mark of a source": of("Brie", 7, "cheese[1] of"),
	} {
		if name == "the mark of a source" {
			// Such marks are taken out of both, so a sentence copied with one still stands.
			if err != nil {
				t.Errorf("%s is refused: %v", name, err)
			}
			continue
		}
		if !errors.Is(err, ErrSource) || !strings.HasPrefix(err.Error(), "brie: ") {
			t.Errorf("%s is answered with %v", name, err)
		}
	}
	if err := of("Brie", 9, "It is made of milk."); err == nil {
		t.Error("a page that is not there is no fault")
	}
}

// FR-026: a phrase stands in a document whole or as the parts of a table's row; a document
// whose words cannot be read says so.
func TestAPhraseIsHeldToItsDocument(t *testing.T) {
	t.Parallel()
	plain, err := Plain([]byte("<?xml version=\"1.0\"?><doc><p>Fat in dry\n matter: at least 45 %</p><tr><td>Weight</td><td>250 g</td><td>Small</td></tr><p>CO<sub>2</sub> escapes [3,4].</p><p>It is stretched (<xref ref-type=\"bibr\" rid=\"b\">2</xref>, <xref ref-type=\"bibr\" rid=\"c\"><italic toggle=\"yes\">22</italic></xref>) and blue<sup><xref ref-type=\"bibr\" rid=\"b\">1</xref>,<xref ref-type=\"bibr\" rid=\"c\">2</xref></sup>, says Banjara (<xref ref-type=\"bibr\" rid=\"d\">2015</xref>).</p></doc>"))
	if err != nil {
		t.Fatal(err)
	}
	for phrase, want := range map[string]bool{
		"Fat in dry matter: at least 45 %":               true,
		"Weight: 250 g [Small]":                          true,
		"CO₂ escapes.":                                   true,
		"It is stretched and blue, says Banjara (2015).": true,
		"says Banjara.":                                  false,
		"Fat in dry matter: at least 54 %":               false,
		"Weight: 260 g [Small]":                          false,
		"Weight: 250 g [Large]":                          false,
		"at most 45 %":                                   false,
	} {
		if got := Stands(plain, phrase); got != want {
			t.Errorf("%q stands: %v", phrase, got)
		}
	}
	for _, body := range []string{"%PDF-1.7 at least 45 %", "<doc"} {
		if _, err := Plain([]byte(body)); !errors.Is(err, ErrNoWords) {
			t.Errorf("%q is answered with %v", body, err)
		}
	}
}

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
		if _, err := Paper(address); !errors.Is(err, ErrSource) {
			t.Errorf("%s is answered with %v", address, err)
		}
	}
}

// What is fetched is whole, within bounds and an answer.
func TestWhatIsFetched(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/accepted":
			w.WriteHeader(http.StatusAccepted)
		case "/none":
			w.WriteHeader(http.StatusNotFound)
		case "/long":
			_, _ = w.Write([]byte("more than four"))
			return
		}
		_, _ = w.Write([]byte(r.Header.Get(speak)))
	}))
	t.Cleanup(srv.Close)
	from := Asked{Client: srv.Client(), Most: 4}
	for _, path := range []string{"/", "/accepted"} {
		if body, err := from.Bytes(context.Background(), srv.URL+path); err != nil || string(body) != language {
			t.Errorf("%s answered %q, %v", path, body, err)
		}
	}
	for _, link := range []string{srv.URL + "/none", srv.URL + "/long", "http://127.0.0.1:0/", ":"} {
		if _, err := from.Bytes(context.Background(), link); err == nil {
			t.Errorf("%s is no fault", link)
		}
	}
}
