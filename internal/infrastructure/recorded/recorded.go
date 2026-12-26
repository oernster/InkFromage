// Package recorded is where what the reader records of cheeses is kept.
package recorded

import (
	"path/filepath"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/statefile"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
)

const (
	tastingsFile = "tastings.json"
	tastingsDir  = "tastings"
	toTryFile    = "to-try.json"
	// The formats version the files.
	tastingsFormat, toTryFormat = 1, 1
)

// In is what is recorded in a folder.
func In(folder string, log logging.Logger) application.Own {
	return application.Own{
		Tastings: statefile.New[[]tastings.Tasting](filepath.Join(folder, tastingsFile), tastingsFormat),
		Books:    notebooks.ByNumber(filepath.Join(folder, tastingsDir), log),
		ToTry:    statefile.New[[]string](filepath.Join(folder, toTryFile), toTryFormat),
		Today:    func() dates.Date { return dates.Of(time.Now()) },
	}
}
