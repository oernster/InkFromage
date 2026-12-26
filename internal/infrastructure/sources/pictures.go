package sources

import (
	"context"
	"fmt"
	"image"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/pinned"

	"inkfromage/internal/domain/cited"
)

// The rooms the pictures are made for: a page of its own and a tile of a list.
var (
	WholeRoom = image.Pt(960, 960)
	SmallRoom = image.Pt(500, 500)
)

// pictureQuality is how closely the JPEGs keep to the originals, of 100.
const pictureQuality = 85

// Bytes fetches what an address answers.
type Bytes interface {
	Bytes(ctx context.Context, link string) ([]byte, error)
}

// had is a picture that is fetched already.
type had struct{ image.Image }

// Picture answers freepicture.Images.
func (h had) Picture(context.Context, string) (image.Image, error) { return h.Image, nil }

// Photograph makes the two pictures built in of the copy that p names (FR-021). One smaller
// than its room is not enlarged.
func Photograph(ctx context.Context, from Bytes, may picture.Limits, within func(image.Image, image.Point) image.Image, p cited.Picture) (whole, small []byte, err error) {
	if at, free := freepicture.Licence(p.Licence); !free || at != p.LicenceAddress {
		return nil, nil, fmt.Errorf("%w: %s is under %q at %q", ErrSource, p.File, p.Licence, p.LicenceAddress)
	}
	body, err := from.Bytes(ctx, p.Copy)
	if err != nil {
		return nil, nil, err
	}
	if err := pinned.Check(p.File, p.Sum, body); err != nil {
		return nil, nil, err
	}
	img, err := may.Decode(body)
	if err != nil {
		return nil, nil, err
	}
	size := img.Bounds().Size()
	shrunk := func(img image.Image, room image.Point) image.Image {
		if size.X <= room.X && size.Y <= room.Y {
			return img
		}
		return within(img, room)
	}
	for _, one := range []struct {
		room image.Point
		into *[]byte
	}{{WholeRoom, &whole}, {SmallRoom, &small}} {
		maker := freepicture.Maker{Images: had{img}, Room: one.room, Within: shrunk, Quality: pictureQuality}
		made, err := maker.Make(ctx, article.Picture{Name: p.File, Link: p.Copy, Author: p.Maker, Licence: p.Licence, Width: size.X, Height: size.Y})
		if err != nil {
			return nil, nil, err
		}
		*one.into = made.JPEG
	}
	return whole, small, nil
}
