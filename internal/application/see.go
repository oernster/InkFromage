package application

// The pages one subject leads to in another. Each ID is one the atlas holds.

// SeeCheese shows a cheese's page.
func (d *Desk) SeeCheese(id string) {
	d.page.Subject, d.page.Cheeses.View, d.page.Cheeses.Cheese = Cheeses, OneCheese, id
}

// SeeCountry shows a country's page by its code; SeeCountries the list of them.
func (d *Desk) SeeCountry(code string) {
	d.page.Subject, d.page.World = World, WorldAt{View: OneCountry, Country: code, Map: d.page.World.Map}
}

func (d *Desk) SeeCountries() { d.page.Subject, d.page.World.View = World, CountryList }

// SeeStep shows a step of the making.
func (d *Desk) SeeStep(id string) {
	d.page.Subject, d.page.Making = Making, MakingAt{View: OneStep, Step: id}
}

// SeeMicrobe shows a microbe's page.
func (d *Desk) SeeMicrobe(id string) {
	d.page.Subject, d.page.Microbes.View, d.page.Microbes.Microbe = Microbes, OneMicrobe, id
}

// SeeMoment shows a moment's page.
func (d *Desk) SeeMoment(id string) {
	d.page.Subject, d.page.History.View, d.page.History.Moment = History, OneMoment, id
}

// SeeTasting shows a tasting by its number.
func (d *Desk) SeeTasting(number int) {
	d.back = d.page
	d.page.Subject, d.page.Tastings.View, d.page.Tastings.Tasting = Tastings, OneTasting, number
}
