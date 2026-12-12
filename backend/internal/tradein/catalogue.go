package tradein

// Phones we quote online. Launch prices are official Nepal prices in NPR from the research notes
// (research_notes/Used phone depreciation and damage maths/*). Where no Nepal price was found the
// price is an ESTIMATE, marked in Source: replace it with the real figure when you have it.
// To add a phone, add an entry here; the server syncs tradein_models on start.

const (
	srcNotes    = "Nepal launch price (research notes)"
	srcEstimate = "ESTIMATE: scaled from the nearest model with a known Nepal price"
	srcIndia    = "ESTIMATE: India launch price × 1.6 (no Nepal price found)"
)

func sto(pairs ...any) []StorageOption {
	out := make([]StorageOption, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, StorageOption{Name: pairs[i].(string), LaunchNpr: pairs[i+1].(int)})
	}
	return out
}

// ipc builds the big-part repair costs of an iPhone (Table 6).
func ipc(screen, battery, back, camera, port int) RepairCosts {
	return RepairCosts{Screen: screen, Battery: battery, Back: back, RearCamera: camera, Port: port}
}

// Catalogue is every phone we quote online, in display order within each brand.
var Catalogue = []*Model{
	// ---------------------------------------------------------------- Apple
	// Age counts from the September global launch (16e: February 2025).
	{ID: "iphone-17-pro-max", Brand: "Apple", Name: "iPhone 17 Pro Max", Tier: "iphone-pro-max", Launch: Month{2025, 9},
		Storages: sto("256 GB", 239999, "512 GB", 277999, "1 TB", 315999, "2 TB", 353999), FrontBackBundle: true,
		Costs: ipc(50000, 14000, 13000, 14000, 7000), Source: srcNotes + " (256 GB); larger sizes " + srcEstimate},
	{ID: "iphone-17-pro", Brand: "Apple", Name: "iPhone 17 Pro", Tier: "iphone-pro", Launch: Month{2025, 9},
		Storages: sto("256 GB", 220999, "512 GB", 258999, "1 TB", 296999), FrontBackBundle: true,
		Costs: ipc(45000, 14000, 13000, 14000, 7000), Source: srcNotes + " (256 GB); larger sizes " + srcEstimate},
	{ID: "iphone-air", Brand: "Apple", Name: "iPhone Air", Tier: "iphone-air", Launch: Month{2025, 9},
		Storages: sto("256 GB", 200999, "512 GB", 238999, "1 TB", 276999), FrontBackBundle: true,
		Costs: ipc(40000, 12000, 12000, 10000, 7000), Source: srcEstimate},
	{ID: "iphone-17", Brand: "Apple", Name: "iPhone 17", Tier: "iphone", Launch: Month{2025, 9},
		Storages: sto("256 GB", 173999, "512 GB", 211999), FrontBackBundle: true,
		Costs: ipc(40000, 12000, 12000, 10000, 7000), Source: srcNotes + " (256 GB); 512 GB " + srcEstimate},
	{ID: "iphone-16-pro-max", Brand: "Apple", Name: "iPhone 16 Pro Max", Tier: "iphone-pro-max", Launch: Month{2024, 9},
		Storages: sto("256 GB", 232500, "512 GB", 270500, "1 TB", 308000), FrontBackBundle: true,
		Costs: ipc(50000, 14000, 12000, 14000, 7000), Source: srcNotes},
	{ID: "iphone-16-pro", Brand: "Apple", Name: "iPhone 16 Pro", Tier: "iphone-pro", Launch: Month{2024, 9},
		Storages: sto("128 GB", 193500, "256 GB", 213500, "512 GB", 251500, "1 TB", 289500), FrontBackBundle: true,
		Costs: ipc(42000, 14000, 12000, 14000, 7000), Source: srcEstimate},
	{ID: "iphone-16-plus", Brand: "Apple", Name: "iPhone 16 Plus", Tier: "iphone-plus", Launch: Month{2024, 9},
		Storages: sto("128 GB", 171500, "256 GB", 191500, "512 GB", 229500), FrontBackBundle: true,
		Costs: ipc(38000, 12000, 10000, 10000, 7000), Source: srcEstimate},
	{ID: "iphone-16", Brand: "Apple", Name: "iPhone 16", Tier: "iphone", Launch: Month{2024, 9},
		Storages: sto("128 GB", 152500, "256 GB", 172500, "512 GB", 210500), CurrentNpr: 165099, FrontBackBundle: true,
		Costs: ipc(33000, 12000, 10000, 10000, 7000), Source: srcNotes + " (128 GB; now 165,099); larger sizes " + srcEstimate},
	{ID: "iphone-16e", Brand: "Apple", Name: "iPhone 16e", Tier: "iphone-plus", Launch: Month{2025, 2},
		Storages: sto("128 GB", 114500, "256 GB", 134500, "512 GB", 172500), FrontBackBundle: true,
		Costs: ipc(27000, 12000, 10000, 10000, 7000), Source: srcEstimate},
	{ID: "iphone-15-pro-max", Brand: "Apple", Name: "iPhone 15 Pro Max", Tier: "iphone-pro-max", Launch: Month{2023, 9},
		Storages: sto("256 GB", 233500, "512 GB", 271500, "1 TB", 309500),
		Costs:    ipc(42000, 12000, 12000, 14000, 7000), Source: srcNotes},
	{ID: "iphone-15-pro", Brand: "Apple", Name: "iPhone 15 Pro", Tier: "iphone-pro", Launch: Month{2023, 9},
		Storages: sto("128 GB", 194500, "256 GB", 214500, "512 GB", 252500, "1 TB", 290500),
		Costs:    ipc(40000, 12000, 12000, 14000, 7000), Source: srcEstimate},
	{ID: "iphone-15-plus", Brand: "Apple", Name: "iPhone 15 Plus", Tier: "iphone-plus", Launch: Month{2023, 9},
		Storages: sto("128 GB", 177500, "256 GB", 197500, "512 GB", 235500),
		Costs:    ipc(38000, 10000, 12000, 10000, 7000), Source: srcEstimate},
	{ID: "iphone-15", Brand: "Apple", Name: "iPhone 15", Tier: "iphone", Launch: Month{2023, 9},
		Storages: sto("128 GB", 157500, "256 GB", 177500, "512 GB", 215500),
		Costs:    ipc(35000, 10000, 12000, 10000, 7000), Source: srcNotes + " (128 GB); larger sizes " + srcEstimate},
	{ID: "iphone-14-pro-max", Brand: "Apple", Name: "iPhone 14 Pro Max", Tier: "iphone-pro-max", Launch: Month{2022, 9},
		Storages: sto("128 GB", 198890, "256 GB", 217790, "512 GB", 255790, "1 TB", 293790),
		Costs:    ipc(40000, 12000, 8000, 12000, 5000), Source: srcNotes + " (128/256 GB); larger sizes " + srcEstimate},
	{ID: "iphone-14-pro", Brand: "Apple", Name: "iPhone 14 Pro", Tier: "iphone-pro", Launch: Month{2022, 9},
		Storages: sto("128 GB", 180190, "256 GB", 199090, "512 GB", 237090, "1 TB", 275090),
		Costs:    ipc(35000, 12000, 8000, 12000, 5000), Source: srcNotes + " (128 GB); larger sizes " + srcEstimate},
	{ID: "iphone-14-plus", Brand: "Apple", Name: "iPhone 14 Plus", Tier: "iphone-plus", Launch: Month{2022, 9},
		Storages: sto("128 GB", 173990, "256 GB", 192890, "512 GB", 230890), NonGenuineScreenPenalty: 0.15,
		Costs: ipc(32000, 9000, 8000, 10000, 5000), Source: srcNotes + " (128 GB); larger sizes " + srcEstimate},
	{ID: "iphone-14", Brand: "Apple", Name: "iPhone 14", Tier: "iphone", Launch: Month{2022, 9},
		Storages: sto("128 GB", 154990, "256 GB", 173890, "512 GB", 211890), NonGenuineScreenPenalty: 0.15,
		Costs: ipc(27000, 9000, 8000, 10000, 5000), Source: srcEstimate},
	{ID: "iphone-13-pro-max", Brand: "Apple", Name: "iPhone 13 Pro Max", Tier: "iphone-pro-max", Launch: Month{2021, 9},
		Storages: sto("128 GB", 189900, "256 GB", 205900, "512 GB", 241900, "1 TB", 277900), NonGenuineScreenPenalty: 0.15,
		Costs: ipc(30000, 6500, 8000, 9000, 5000), Source: srcNotes + " (128/256 GB); larger sizes " + srcEstimate},
	{ID: "iphone-13-pro", Brand: "Apple", Name: "iPhone 13 Pro", Tier: "iphone-pro", Launch: Month{2021, 9},
		Storages: sto("128 GB", 172900, "256 GB", 188900, "512 GB", 224900, "1 TB", 260900), NonGenuineScreenPenalty: 0.15,
		Costs: ipc(28000, 6000, 8000, 9000, 5000), Source: srcEstimate},
	{ID: "iphone-13", Brand: "Apple", Name: "iPhone 13", Tier: "iphone", Launch: Month{2021, 9},
		Storages: sto("128 GB", 137990, "256 GB", 153990, "512 GB", 189990), NonGenuineScreenPenalty: 0.15,
		Costs: ipc(25000, 5000, 8000, 7000, 4500), Source: srcNotes + " (128 GB); larger sizes " + srcEstimate},
	{ID: "iphone-13-mini", Brand: "Apple", Name: "iPhone 13 mini", Tier: "iphone-plus", Launch: Month{2021, 9},
		Storages: sto("128 GB", 119900, "256 GB", 135900, "512 GB", 171900), NonGenuineScreenPenalty: 0.15,
		Costs: ipc(22000, 5000, 8000, 7000, 4500), Source: srcEstimate},
	{ID: "iphone-12-pro-max", Brand: "Apple", Name: "iPhone 12 Pro Max", Tier: "iphone-pro-max", Launch: Month{2020, 10},
		Storages: sto("128 GB", 174900, "256 GB", 190900, "512 GB", 222900), NonGenuineScreenPenalty: 0.15,
		Costs: ipc(20000, 6000, 4000, 9000, 4500), Source: srcEstimate},
	{ID: "iphone-12-pro", Brand: "Apple", Name: "iPhone 12 Pro", Tier: "iphone-pro", Launch: Month{2020, 10},
		Storages: sto("128 GB", 159900, "256 GB", 175900, "512 GB", 207900), NonGenuineScreenPenalty: 0.15,
		Costs: ipc(18000, 6000, 4000, 9000, 4500), Source: srcEstimate},
	{ID: "iphone-12", Brand: "Apple", Name: "iPhone 12", Tier: "iphone", Launch: Month{2020, 10},
		Storages: sto("64 GB", 129900, "128 GB", 137900, "256 GB", 153900), NonGenuineScreenPenalty: 0.15,
		Costs: ipc(16000, 5000, 4000, 7000, 4500), Source: srcEstimate},
	{ID: "iphone-12-mini", Brand: "Apple", Name: "iPhone 12 mini", Tier: "iphone-plus", Launch: Month{2020, 10},
		Storages: sto("64 GB", 109900, "128 GB", 117900, "256 GB", 133900), NonGenuineScreenPenalty: 0.15,
		Costs: ipc(15000, 5000, 4000, 7000, 4500), Source: srcEstimate},
	{ID: "iphone-11-pro-max", Brand: "Apple", Name: "iPhone 11 Pro Max", Tier: "iphone-pro-max", Launch: Month{2019, 9},
		Storages: sto("64 GB", 164900, "256 GB", 188900, "512 GB", 220900), NonGenuineScreenPenalty: 0.15, ChargerInBox: true,
		Costs: ipc(19000, 6000, 4000, 9000, 4500), Source: srcEstimate},
	{ID: "iphone-11-pro", Brand: "Apple", Name: "iPhone 11 Pro", Tier: "iphone-pro", Launch: Month{2019, 9},
		Storages: sto("64 GB", 149900, "256 GB", 173900, "512 GB", 205900), NonGenuineScreenPenalty: 0.15, ChargerInBox: true,
		Costs: ipc(17000, 6000, 4000, 9000, 4500), Source: srcEstimate},
	{ID: "iphone-11", Brand: "Apple", Name: "iPhone 11", Tier: "iphone", Launch: Month{2019, 9},
		Storages: sto("64 GB", 117900, "128 GB", 125900, "256 GB", 141900), NonGenuineScreenPenalty: 0.15, ChargerInBox: true,
		Costs: ipc(15000, 5000, 4000, 7000, 4500), Source: srcEstimate},

	// ---------------------------------------------------------------- Samsung
	// Age counts from the Nepal launch month.
	{ID: "galaxy-s26-ultra", Brand: "Samsung", Name: "Galaxy S26 Ultra", Tier: "galaxy-s-ultra", Launch: Month{2026, 3},
		Storages: sto("256 GB", 212999, "512 GB", 242999, "1 TB", 293999), CurrentNpr: 224999,
		Costs: RepairCosts{Screen: 50700}, Source: srcNotes + " (now 224,999 / 259,999); screen cost uses the S25 Ultra's"},
	{ID: "galaxy-s25-ultra", Brand: "Samsung", Name: "Galaxy S25 Ultra", Tier: "galaxy-s-ultra", Launch: Month{2025, 2},
		Storages: sto("256 GB", 184999, "512 GB", 199999, "1 TB", 234999), Costs: RepairCosts{Screen: 50700}, Source: srcNotes},
	{ID: "galaxy-s25", Brand: "Samsung", Name: "Galaxy S25", Tier: "galaxy-s", Launch: Month{2025, 2},
		Storages: sto("128 GB", 104999, "256 GB", 124999), Costs: RepairCosts{Screen: 26000},
		Source: srcNotes + " (128 GB); 256 GB " + srcEstimate},
	{ID: "galaxy-s25-fe", Brand: "Samsung", Name: "Galaxy S25 FE", Tier: "galaxy-s", Launch: Month{2025, 10},
		Storages: sto("128 GB", 94999, "256 GB", 104999), Costs: RepairCosts{Screen: 18200, Battery: 5000, Back: 4000},
		Source: srcEstimate + " (S24 FE price)"},
	{ID: "galaxy-s24-ultra", Brand: "Samsung", Name: "Galaxy S24 Ultra", Tier: "galaxy-s-ultra", Launch: Month{2024, 2},
		Storages: sto("256 GB", 184999, "512 GB", 199999, "1 TB", 234999), Costs: RepairCosts{Screen: 49300},
		Source: srcNotes + " (256 GB; the later cut to 159,999 is a routine successor cut); larger sizes " + srcEstimate},
	{ID: "galaxy-s24", Brand: "Samsung", Name: "Galaxy S24", Tier: "galaxy-s", Launch: Month{2024, 2},
		Storages: sto("128 GB", 99999, "256 GB", 119999), Costs: RepairCosts{Screen: 22450}, Source: srcNotes},
	{ID: "galaxy-s24-fe", Brand: "Samsung", Name: "Galaxy S24 FE", Tier: "galaxy-s", Launch: Month{2024, 10},
		Storages: sto("128 GB", 94999, "256 GB", 104999), Costs: RepairCosts{Screen: 16400, Battery: 5000, Back: 4000},
		Source: srcNotes + " (128 GB); 256 GB " + srcEstimate},
	{ID: "galaxy-s23-ultra", Brand: "Samsung", Name: "Galaxy S23 Ultra", Tier: "galaxy-s-ultra", Launch: Month{2023, 2},
		Storages: sto("256 GB", 191999, "512 GB", 209999), Costs: RepairCosts{Screen: 36200}, Source: srcNotes},
	{ID: "galaxy-s23-fe", Brand: "Samsung", Name: "Galaxy S23 FE", Tier: "galaxy-s", Launch: Month{2023, 11},
		Storages: sto("128 GB", 85999, "256 GB", 95999), Costs: RepairCosts{Screen: 16000, Battery: 5000, Back: 4000},
		Source: srcNotes + " (128 GB); 256 GB and screen cost " + srcEstimate},
	{ID: "galaxy-z-fold7", Brand: "Samsung", Name: "Galaxy Z Fold7", Tier: "galaxy-z", Launch: Month{2025, 8},
		Storages: sto("256 GB", 259999, "512 GB", 284999), ScreenManual: true, Costs: RepairCosts{Back: 9600},
		Source: srcNotes + " (256 GB); 512 GB " + srcEstimate},
	{ID: "galaxy-z-fold6", Brand: "Samsung", Name: "Galaxy Z Fold6", Tier: "galaxy-z", Launch: Month{2024, 8},
		Storages: sto("256 GB", 214999, "512 GB", 239999), ScreenManual: true, Costs: RepairCosts{Back: 9600},
		Source: srcNotes + " (256 GB); 512 GB " + srcEstimate},
	{ID: "galaxy-z-flip6", Brand: "Samsung", Name: "Galaxy Z Flip6", Tier: "galaxy-z", Launch: Month{2024, 8},
		Storages: sto("256 GB", 139999, "512 GB", 154999), ScreenManual: true,
		Source: srcNotes + " (the later cut to 99,999 is a successor cut); 512 GB " + srcEstimate},
	{ID: "galaxy-a56", Brand: "Samsung", Name: "Galaxy A56", Tier: "galaxy-a-mid", Launch: Month{2025, 3},
		Storages: sto("256 GB", 65999), CurrentNpr: 71999, Costs: RepairCosts{Screen: 10400}, Source: srcNotes + " (8/256; now 71,999)"},
	{ID: "galaxy-a55", Brand: "Samsung", Name: "Galaxy A55", Tier: "galaxy-a-mid", Launch: Month{2024, 3},
		Storages: sto("256 GB", 62999), Costs: RepairCosts{Screen: 17460}, Source: srcNotes + " (8/256)"},
	{ID: "galaxy-a36", Brand: "Samsung", Name: "Galaxy A36", Tier: "galaxy-a-mid", Launch: Month{2025, 3},
		Storages: sto("256 GB", 54999), CurrentNpr: 59999, Costs: RepairCosts{Screen: 16900}, Source: srcNotes + " (8/256; now 59,999)"},
	{ID: "galaxy-a35", Brand: "Samsung", Name: "Galaxy A35", Tier: "galaxy-a-mid", Launch: Month{2024, 3},
		Storages: sto("128 GB", 46999), Costs: RepairCosts{Screen: 15600}, Source: srcNotes},

	// ---------------------------------------------------------------- Xiaomi
	{ID: "redmi-note-14-pro-plus", Brand: "Xiaomi", Name: "Redmi Note 14 Pro+ 5G", Tier: "redmi-note", Launch: Month{2025, 1},
		Storages: sto("256 GB", 49999, "512 GB", 54999), ChargerInBox: true, Costs: RepairCosts{Screen: 11000}, Source: srcNotes},
	{ID: "redmi-note-14-pro", Brand: "Xiaomi", Name: "Redmi Note 14 Pro 5G", Tier: "redmi-note", Launch: Month{2025, 1},
		Storages: sto("256 GB", 39999, "512 GB", 44999), ChargerInBox: true, Costs: RepairCosts{Screen: 10400}, Source: srcNotes},
	{ID: "redmi-note-13-pro-plus", Brand: "Xiaomi", Name: "Redmi Note 13 Pro+ 5G", Tier: "redmi-note", Launch: Month{2024, 2},
		Storages: sto("256 GB", 47999), ChargerInBox: true, Costs: RepairCosts{Screen: 12500}, Source: srcNotes},
	{ID: "redmi-note-13-pro", Brand: "Xiaomi", Name: "Redmi Note 13 Pro", Tier: "redmi-note", Launch: Month{2024, 2},
		Storages: sto("256 GB", 39999), ChargerInBox: true, Costs: RepairCosts{Screen: 10000},
		Source: srcNotes + "; screen cost " + srcEstimate},

	// ---------------------------------------------------------------- OnePlus
	{ID: "oneplus-15", Brand: "OnePlus", Name: "OnePlus 15", Tier: "oneplus", Launch: Month{2025, 12},
		Storages: sto("256 GB", 169999, "512 GB", 189999), CurrentNpr: 189999, ChargerInBox: true, Costs: RepairCosts{Screen: 30000},
		Source: srcNotes + " (now 189,999); 512 GB " + srcEstimate},
	{ID: "oneplus-15r", Brand: "OnePlus", Name: "OnePlus 15R", Tier: "oneplus", Launch: Month{2025, 12},
		Storages: sto("256 GB", 106999), ChargerInBox: true, Costs: RepairCosts{Screen: 18000}, Source: srcNotes},
	{ID: "oneplus-12r", Brand: "OnePlus", Name: "OnePlus 12R", Tier: "oneplus", Launch: Month{2024, 2},
		Storages: sto("256 GB", 90999), ChargerInBox: true, Costs: RepairCosts{Screen: 18000}, Source: srcNotes + " (16/256)"},

	// ---------------------------------------------------------------- Vivo, Oppo, Realme
	{ID: "vivo-v60", Brand: "Vivo", Name: "Vivo V60", Tier: "vivo-oppo-realme-mid", Launch: Month{2025, 9},
		Storages: sto("128 GB", 59199), ChargerInBox: true, Costs: RepairCosts{Screen: 16300}, Source: srcIndia},
	{ID: "vivo-v50", Brand: "Vivo", Name: "Vivo V50", Tier: "vivo-oppo-realme-mid", Launch: Month{2025, 3},
		Storages: sto("128 GB", 55999), ChargerInBox: true, Costs: RepairCosts{Screen: 16300}, Source: srcIndia},
	{ID: "vivo-v40", Brand: "Vivo", Name: "Vivo V40", Tier: "vivo-oppo-realme-mid", Launch: Month{2024, 9},
		Storages: sto("128 GB", 55999), ChargerInBox: true, Costs: RepairCosts{Screen: 16600}, Source: srcIndia},
	{ID: "oppo-reno13", Brand: "Oppo", Name: "Oppo Reno13", Tier: "vivo-oppo-realme-mid", Launch: Month{2025, 2},
		Storages: sto("128 GB", 60799), ChargerInBox: true,
		Costs:  RepairCosts{Screen: 15000, Battery: 7000, Back: 4500, Port: 2500, RearCamera: 8000, Fingerprint: 2000},
		Source: srcIndia + "; screen cost " + srcEstimate},
	{ID: "realme-14-pro-plus", Brand: "Realme", Name: "Realme 14 Pro+", Tier: "vivo-oppo-realme-mid", Launch: Month{2025, 2},
		Storages: sto("128 GB", 47999), ChargerInBox: true,
		Costs:  RepairCosts{Screen: 15800, Battery: 7000, Back: 4500, Port: 2500, RearCamera: 8000, Fingerprint: 2000},
		Source: srcIndia + "; screen cost uses the 12 Pro+'s"},
}

var catalogueByID = func() map[string]*Model {
	out := make(map[string]*Model, len(Catalogue))
	for _, m := range Catalogue {
		if _, dup := out[m.ID]; dup {
			panic("tradein: duplicate model id " + m.ID)
		}
		if Tiers[m.Tier] == nil {
			panic("tradein: unknown tier " + m.Tier + " for " + m.ID)
		}
		if len(m.Storages) == 0 {
			panic("tradein: no storages for " + m.ID)
		}
		out[m.ID] = m
	}
	return out
}()

// FindModel returns a catalogue model by id.
func FindModel(id string) *Model { return catalogueByID[id] }
