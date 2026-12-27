package sources

import (
	"fmt"
	"path"

	"remarkablepro-common/infrastructure/sources"
)

// papers is where PubMed Central answers with a paper itself, by its number.
const papers = "https://eutils.ncbi.nlm.nih.gov/entrez/eutils/efetch.fcgi?db=pmc&rettype=xml&id="

// numbered begins the name of a paper there.
const numbered = "PMC"

// Paper is where the paper is had whose page for readers is at address.
func Paper(address string) (string, error) {
	name := path.Base(address)
	if len(name) <= len(numbered) || name[:len(numbered)] != numbered {
		return "", fmt.Errorf("%w: %s is no paper of PubMed Central", sources.ErrSource, address)
	}
	return papers + name[len(numbered):], nil
}
