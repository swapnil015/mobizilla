package seed

import c "mobizilla/backend/internal/catalog"

type product struct {
	Slug, Title, FullTitle, Category, Brand string
	Badge, Tone                             string
	Specs                                   []string
	Highlight                               string
	Price, MRP                              int
	Art                                     c.Art
	Image                                   string
	Stock                                   int
	Featured                                bool
	GradeLabel                              string
	Rating                                  float64
	Reviews                                 int
	Colours                                 []c.Colour
	Variants                                []c.Variant
	Description                             []string
	SpecTable                               []c.SpecRow
	InTheBox                                []string
	WarrantyMonths                          int
}

func phoneArt(screen, frame string) c.Art { return c.Art{Kind: "phone", Screen: screen, Frame: frame} }
func laptopArt(screen, body string) c.Art { return c.Art{Kind: "laptop", Screen: screen, Body: body} }
func partArt(body string) c.Art           { return c.Art{Kind: "part", Body: body} }
func headphonesArt(body string) c.Art     { return c.Art{Kind: "headphones", Body: body} }
func rows(kv ...string) []c.SpecRow {
	out := make([]c.SpecRow, 0, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		out = append(out, c.SpecRow{Label: kv[i], Value: kv[i+1]})
	}
	return out
}

const (
	partLight = "#ECEBE6"
	partDark  = "#1F2A24"
	partAmber = "#D4920A"
	partBlue  = "#2D4E8A"
)

// check40 is the shared paragraph about the inspection every refurbished device passes.
const check40 = "Every device passes our 40-point check before it goes on sale: battery health, display, touch, cameras, speakers, microphones, buttons, Face ID or fingerprint, network and charging. It is wiped with a certified data erase and reset to factory settings."

var products = []product{
	{
		Slug: "iphone-13-128-grade-a", Title: "iPhone 13 · 128 GB", FullTitle: "Apple iPhone 13 · 128 GB · Midnight",
		Category: "phones", Brand: "Apple", Badge: "GRADE A", Tone: "green",
		Specs: []string{"A15", "128 GB", "Midnight"}, Highlight: "Battery 91% · 6-month warranty",
		Price: 57500, MRP: 72000, Art: phoneArt("#3E7F5E", "#1C2420"), Stock: 3, Featured: true,
		GradeLabel: "GRADE A · LIKE NEW", Rating: 4.7, Reviews: 212,
		Colours: []c.Colour{{Name: "Midnight", Hex: "#1C2420"}},
		Description: []string{
			"A clean, fast iPhone 13 with no visible marks at arm's length and the battery at 91% health. The A15 chip still runs the latest iOS smoothly, and the dual 12 MP cameras shoot sharp photos day and night.",
			check40,
		},
		SpecTable: rows("Chip", "A15 Bionic", "Storage", "128 GB", "Display", "6.1\" Super Retina XDR OLED", "Camera", "Dual 12 MP (wide + ultra wide), 12 MP front",
			"Battery health", "91%", "Network", "5G, dual SIM (nano + eSIM)", "Condition", "Grade A · like new"),
		InTheBox:       []string{"iPhone 13", "USB-C to Lightning cable", "SIM ejector tool"},
		WarrantyMonths: 6,
	},
	{
		Slug: "galaxy-s23-256", Title: "Galaxy S23 · 256 GB", FullTitle: "Samsung Galaxy S23 · 256 GB · Cream",
		Category: "phones", Brand: "Samsung", Badge: "GRADE A", Tone: "green",
		Specs: []string{"Snapdragon 8 Gen 2", "Cream"}, Highlight: "Battery 94% · 12-month warranty",
		Price: 79000, MRP: 104000, Art: phoneArt("#0B3346", "#E8DCC8"), Stock: 2, Featured: true,
		GradeLabel: "GRADE A · LIKE NEW", Rating: 4.6, Reviews: 98,
		Colours: []c.Colour{{Name: "Cream", Hex: "#E8DCC8"}},
		Description: []string{
			"Compact flagship with the Snapdragon 8 Gen 2 for Galaxy, 8 GB RAM and 256 GB storage. The 6.1\" 120 Hz AMOLED screen is flawless and the battery is at 94% health.",
			check40,
		},
		SpecTable: rows("Chip", "Snapdragon 8 Gen 2 for Galaxy", "Memory", "8 GB RAM", "Storage", "256 GB", "Display", "6.1\" Dynamic AMOLED 2X, 120 Hz",
			"Camera", "50 MP + 12 MP + 10 MP telephoto", "Battery health", "94%", "Condition", "Grade A · like new"),
		InTheBox:       []string{"Galaxy S23", "USB-C cable", "SIM ejector tool"},
		WarrantyMonths: 12,
	},
	{
		Slug: "macbook-pro-13-m1", Title: "MacBook Pro 13\" M1", FullTitle: "MacBook Pro 13\" with M1 chip",
		Category: "laptops", Brand: "Apple", Badge: "GRADE A", Tone: "green",
		Specs: []string{"8 GB", "256 GB", "Space Grey"}, Highlight: "212 battery cycles · 6-month warranty",
		Price: 92000, MRP: 124000, Art: laptopArt("#1F4A3A", "#ECEAE3"), Image: "/images/products/macbook-pro-m1.png",
		Stock: 3, Featured: true, GradeLabel: "GRADE A · LIKE NEW", Rating: 4.6, Reviews: 150,
		Colours: []c.Colour{{Name: "Space Grey", Hex: "#6B6E70"}, {Name: "Silver", Hex: "#D9DADB"}},
		Variants: []c.Variant{
			{ID: "8-256", Label: "8 GB · 256 GB", PriceNpr: 92000},
			{ID: "8-512", Label: "8 GB · 512 GB", PriceNpr: 104000},
			{ID: "16-512", Label: "16 GB · 512 GB", PriceNpr: 118000},
		},
		Description: []string{
			"The M1 MacBook Pro is fast, quiet and runs all day on a charge. This unit passed our 40-point check: the battery is at 212 cycles, the screen has no dead pixels, and the keyboard and trackpad were tested key by key.",
			"It handles up to 10 CPU cores' worth of work, a 16-core Neural Engine, and hardware encode and decode for H.264, HEVC and ProRes. Comes with the original 61 W charger.",
		},
		SpecTable: rows("Chip", "Apple M1, 8-core CPU", "Graphics", "8-core GPU", "Neural Engine", "16-core", "Memory", "8 GB unified memory",
			"Storage", "256 GB SSD", "Display", "13.3\" Retina, 2560 × 1600, 500 nits, True Tone", "Battery", "212 cycles, up to 20 h video playback",
			"Ports", "2 × Thunderbolt / USB 4, 3.5 mm headphone jack", "Weight", "1.4 kg", "Condition", "Grade A · like new"),
		InTheBox:       []string{"MacBook Pro 13\"", "61 W USB-C charger", "USB-C charge cable (2 m)"},
		WarrantyMonths: 12,
	},
	{
		Slug: "wireless-anc-headphones", Title: "Wireless ANC headphones", FullTitle: "Wireless ANC over-ear headphones (open box)",
		Category: "audio", Brand: "Soundcore", Badge: "OPEN BOX", Tone: "ink",
		Specs: []string{"Bluetooth 5.3", "30 h battery"}, Highlight: "Open box · full accessories",
		Price: 6800, MRP: 9500, Art: headphonesArt("#2A302C"), Stock: 4, Featured: true,
		GradeLabel: "OPEN BOX · UNUSED", Rating: 4.4, Reviews: 63,
		Colours: []c.Colour{{Name: "Black", Hex: "#2A302C"}},
		Description: []string{
			"Over-ear headphones with active noise cancelling that takes the edge off traffic, buses and office chatter. Up to 30 hours per charge with ANC on, and a 5-minute charge gives about 2 hours of music.",
			"Open box: the seal was broken for a store demo, every accessory is included and the ear cushions are unused.",
		},
		SpecTable: rows("Connection", "Bluetooth 5.3, multipoint", "Noise cancelling", "Hybrid ANC with transparency mode", "Battery", "Up to 30 h (ANC on)",
			"Charging", "USB-C, fast charge", "Weight", "260 g", "Condition", "Open box, full accessories"),
		InTheBox:       []string{"Headphones", "Carry case", "USB-C cable", "3.5 mm audio cable"},
		WarrantyMonths: 6,
	},
	{
		Slug: "macbook-air-13-m2", Title: "MacBook Air 13\" M2", FullTitle: "MacBook Air 13\" with M2 chip · Midnight",
		Category: "laptops", Brand: "Apple", Badge: "GRADE A", Tone: "green",
		Specs: []string{"8 GB", "256 GB", "Midnight"}, Highlight: "98 cycles · 12-month warranty",
		Price: 112000, MRP: 149000, Art: laptopArt("#3E7F5E", "#2E3642"), Stock: 2,
		GradeLabel: "GRADE A · LIKE NEW", Rating: 4.8, Reviews: 74,
		Colours: []c.Colour{{Name: "Midnight", Hex: "#2E3642"}},
		Description: []string{
			"Thin, silent and fanless, with the M2 chip and a bright 13.6\" Liquid Retina display. Only 98 battery cycles, so you get close to new battery life.",
			check40,
		},
		SpecTable: rows("Chip", "Apple M2, 8-core CPU, 8-core GPU", "Memory", "8 GB unified memory", "Storage", "256 GB SSD",
			"Display", "13.6\" Liquid Retina, 2560 × 1664, 500 nits", "Battery", "98 cycles, up to 18 h", "Ports", "MagSafe 3, 2 × Thunderbolt / USB 4",
			"Weight", "1.24 kg", "Condition", "Grade A · like new"),
		InTheBox:       []string{"MacBook Air 13\"", "30 W USB-C charger", "USB-C to MagSafe 3 cable"},
		WarrantyMonths: 12,
	},
	{
		Slug: "acer-predator-helios-neo-16", Title: "Acer Predator Helios Neo 16", FullTitle: "Acer Predator Helios Neo 16 gaming laptop",
		Category: "laptops", Brand: "Acer", Badge: "GRADE A", Tone: "green",
		Specs: []string{"i9-14900HX", "16 GB", "1 TB"}, Highlight: "Battery 96% · 12-month warranty",
		Price: 70000, MRP: 90500, Art: laptopArt("#0B3346", "#1F2226"), Stock: 1,
		GradeLabel: "GRADE A · LIKE NEW", Rating: 4.5, Reviews: 41,
		Colours: []c.Colour{{Name: "Abyssal Black", Hex: "#1F2226"}},
		Description: []string{
			"A 16\" gaming laptop with a 14th-gen Core i9 and a 165 Hz display. Fans were cleaned and thermal paste replaced during our check, and the battery is at 96% of its design capacity.",
			check40,
		},
		SpecTable: rows("Processor", "Intel Core i9-14900HX", "Memory", "16 GB DDR5", "Storage", "1 TB NVMe SSD", "Display", "16\" WQXGA, 165 Hz",
			"Battery health", "96%", "Weight", "2.6 kg", "Condition", "Grade A · like new"),
		InTheBox:       []string{"Predator Helios Neo 16", "230 W power adapter"},
		WarrantyMonths: 12,
	},
	{
		Slug: "dell-xps-13-9310", Title: "Dell XPS 13 9310", FullTitle: "Dell XPS 13 9310 · Platinum Silver",
		Category: "laptops", Brand: "Dell", Badge: "GRADE B", Tone: "amber",
		Specs: []string{"i7-1185G7", "16 GB", "512 GB"}, Highlight: "Light marks on lid · 6-month warranty",
		Price: 68000, MRP: 85000, Art: laptopArt("#1F4A3A", "#C9CCCE"), Stock: 2,
		GradeLabel: "GRADE B · GOOD", Rating: 4.3, Reviews: 37,
		Colours: []c.Colour{{Name: "Platinum Silver", Hex: "#C9CCCE"}},
		Description: []string{
			"A premium 13\" ultrabook in a machined aluminium body. Grade B: there are light marks on the lid, but the screen, keyboard and trackpad are in excellent shape and everything works perfectly.",
			check40,
		},
		SpecTable: rows("Processor", "Intel Core i7-1185G7", "Memory", "16 GB LPDDR4x", "Storage", "512 GB NVMe SSD", "Display", "13.4\" FHD+ 1920 × 1200",
			"Ports", "2 × Thunderbolt 4, microSD", "Weight", "1.2 kg", "Condition", "Grade B · light marks on lid"),
		InTheBox:       []string{"Dell XPS 13", "45 W USB-C charger", "USB-C to USB-A adapter"},
		WarrantyMonths: 6,
	},
	{
		Slug: "usb-c-61w-charger", Title: "USB-C 61 W charger", FullTitle: "Apple 61 W USB-C power adapter",
		Category: "accessories", Brand: "Apple", Badge: "NEW", Tone: "ink",
		Specs: []string{"Apple original", "1 m cable"}, Highlight: "New, sealed",
		Price: 5200, MRP: 6500, Art: partArt(partLight), Stock: 8,
		GradeLabel: "NEW · SEALED", Rating: 4.8, Reviews: 120,
		Description: []string{
			"Original Apple 61 W USB-C power adapter, new and sealed. Fast-charges MacBook Pro 13\" and Air, and works with any USB-C phone or tablet.",
		},
		SpecTable:      rows("Output", "61 W USB-C Power Delivery", "Input", "100–240 V AC", "Cable", "1 m USB-C", "Compatibility", "MacBook Pro 13\", MacBook Air, iPad, USB-C phones"),
		InTheBox:       []string{"61 W USB-C power adapter", "USB-C cable (1 m)"},
		WarrantyMonths: 6,
	},
	{
		Slug: "iphone-13-oled-display", Title: "iPhone 13 OLED display", FullTitle: "iPhone 13 original OLED display assembly with frame",
		Category: "parts", Brand: "Apple", Badge: "ORIGINAL", Tone: "green",
		Specs: []string{"Original", "with frame"}, Highlight: "Tested · 90-day warranty",
		Price: 14500, MRP: 18000, Art: partArt(partDark), Stock: 4,
		GradeLabel: "ORIGINAL · TESTED", Rating: 4.7, Reviews: 52,
		Description: []string{
			"Original OLED display assembly for iPhone 13, pre-fitted to the frame. Tested for touch, brightness, colour and dead pixels before it leaves the lab. Keeps True Tone after transfer.",
			"Want us to fit it? Screen replacement at the repair lab takes about an hour.",
		},
		SpecTable:      rows("Fits", "iPhone 13 (A2633, A2482)", "Type", "Original OLED, with frame", "Tested", "Touch, 3D colour, brightness, dead pixels", "Warranty", "90 days"),
		InTheBox:       []string{"OLED display assembly with frame", "Adhesive seal"},
		WarrantyMonths: 3,
	},
	{
		Slug: "iphone-12-battery", Title: "iPhone 12 battery", FullTitle: "iPhone 12 / 12 Pro replacement battery",
		Category: "parts", Brand: "Apple", Badge: "NEW", Tone: "ink",
		Specs: []string{"2,815 mAh"}, Highlight: "New · 90-day warranty",
		Price: 2400, MRP: 3200, Art: partArt(partLight), Stock: 10,
		GradeLabel: "NEW", Rating: 4.5, Reviews: 88,
		Description: []string{
			"New 2,815 mAh battery cell for iPhone 12 and 12 Pro, zero cycles. Brings back all-day battery life. Fitting at our lab takes about 30 minutes.",
		},
		SpecTable:      rows("Fits", "iPhone 12, iPhone 12 Pro", "Capacity", "2,815 mAh", "Cycles", "0 (new)", "Warranty", "90 days"),
		InTheBox:       []string{"Battery", "Adhesive strips"},
		WarrantyMonths: 3,
	},
	{
		Slug: "galaxy-s22-charging-port", Title: "Galaxy S22 charging port", FullTitle: "Galaxy S22 USB-C charging port flex with microphone",
		Category: "parts", Brand: "Samsung", Badge: "NEW", Tone: "ink",
		Specs: []string{"USB-C flex", "with mic"}, Highlight: "Tested",
		Price: 1100, MRP: 1500, Art: partArt(partAmber), Stock: 6,
		GradeLabel: "NEW · TESTED", Rating: 4.4, Reviews: 29,
		Description: []string{
			"Replacement USB-C charging port board for Galaxy S22, including the bottom microphone. Fixes loose cables, slow charging and \"moisture detected\" errors caused by a worn port.",
		},
		SpecTable:      rows("Fits", "Galaxy S22 (SM-S901)", "Includes", "USB-C port, bottom microphone", "Tested", "Charging and data", "Warranty", "90 days"),
		InTheBox:       []string{"Charging port flex"},
		WarrantyMonths: 3,
	},
	{
		Slug: "precision-screwdriver-set", Title: "Precision screwdriver set", FullTitle: "64-bit magnetic precision screwdriver set",
		Category: "tools", Brand: "Mobizilla", Badge: "NEW", Tone: "ink",
		Specs: []string{"64 bits", "magnetic"}, Highlight: "New",
		Price: 2300, MRP: 2900, Art: partArt(partBlue), Stock: 12,
		GradeLabel: "NEW", Rating: 4.6, Reviews: 75,
		Description: []string{
			"The driver set our technicians use every day: 64 S2-steel bits including pentalobe, tri-point and Torx, a magnetic aluminium handle and an extension shaft, all in a sorted case.",
		},
		SpecTable:      rows("Bits", "64, S2 steel", "Includes", "Pentalobe P2, tri-point Y000, Torx T2–T8, Phillips, flat", "Handle", "Aluminium, magnetic", "Case", "Labelled storage box"),
		InTheBox:       []string{"Driver handle", "64 bits", "Extension shaft", "Storage case"},
		WarrantyMonths: 6,
	},
	{
		Slug: "iphone-13-128-grade-b", Title: "iPhone 13 · 128 GB", FullTitle: "Apple iPhone 13 · 128 GB · Blue",
		Category: "phones", Brand: "Apple", Badge: "GRADE B", Tone: "amber",
		Specs: []string{"A15", "128 GB", "Blue"}, Highlight: "Battery 86% · 6-month warranty",
		Price: 52000, MRP: 72000, Art: phoneArt("#3E7F5E", "#1C3A5E"), Stock: 2,
		GradeLabel: "GRADE B · GOOD", Rating: 4.5, Reviews: 84,
		Colours: []c.Colour{{Name: "Blue", Hex: "#1C3A5E"}},
		Description: []string{
			"The same fast iPhone 13 for less. Grade B means light scratches on the frame or screen edges that you notice up close; everything works perfectly and the battery is at 86% health.",
			check40,
		},
		SpecTable: rows("Chip", "A15 Bionic", "Storage", "128 GB", "Display", "6.1\" Super Retina XDR OLED", "Camera", "Dual 12 MP, 12 MP front",
			"Battery health", "86%", "Condition", "Grade B · light scratches"),
		InTheBox:       []string{"iPhone 13", "USB-C to Lightning cable", "SIM ejector tool"},
		WarrantyMonths: 6,
	},
	{
		Slug: "iphone-14-128-grade-a", Title: "iPhone 14 · 128 GB", FullTitle: "Apple iPhone 14 · 128 GB · Midnight",
		Category: "phones", Brand: "Apple", Badge: "GRADE A", Tone: "green",
		Specs: []string{"A15 Bionic", "128 GB", "Midnight"}, Highlight: "Battery 95% · 12-month warranty",
		Price: 90000, MRP: 100000, Art: phoneArt("#0B3346", "#1C2420"), Stock: 2,
		GradeLabel: "GRADE A · LIKE NEW", Rating: 4.8, Reviews: 66,
		Colours: []c.Colour{{Name: "Midnight", Hex: "#1C2420"}},
		Description: []string{
			"Like-new iPhone 14 with the battery at 95% health and a 12-month warranty. Crash Detection, Action mode video and a brighter main camera than the iPhone 13.",
			check40,
		},
		SpecTable: rows("Chip", "A15 Bionic (5-core GPU)", "Storage", "128 GB", "Display", "6.1\" Super Retina XDR OLED", "Camera", "12 MP main + 12 MP ultra wide, 12 MP front with autofocus",
			"Battery health", "95%", "Network", "5G, dual eSIM + nano SIM", "Condition", "Grade A · like new"),
		InTheBox:       []string{"iPhone 14", "USB-C to Lightning cable", "SIM ejector tool"},
		WarrantyMonths: 12,
	},
	{
		Slug: "iphone-12-64-grade-a", Title: "iPhone 12 · 64 GB", FullTitle: "Apple iPhone 12 · 64 GB · White",
		Category: "phones", Brand: "Apple", Badge: "GRADE A", Tone: "green",
		Specs: []string{"A14", "64 GB", "White"}, Highlight: "Battery 89% · 6-month warranty",
		Price: 42000, MRP: 60000, Art: phoneArt("#1F4A3A", "#E9E7E1"), Stock: 3,
		GradeLabel: "GRADE A · LIKE NEW", Rating: 4.5, Reviews: 131,
		Colours: []c.Colour{{Name: "White", Hex: "#E9E7E1"}},
		Description: []string{
			"A great first iPhone: 5G, OLED display, Ceramic Shield front and MagSafe. Battery at 89% health.",
			check40,
		},
		SpecTable: rows("Chip", "A14 Bionic", "Storage", "64 GB", "Display", "6.1\" Super Retina XDR OLED", "Camera", "Dual 12 MP, 12 MP front",
			"Battery health", "89%", "Condition", "Grade A · like new"),
		InTheBox:       []string{"iPhone 12", "USB-C to Lightning cable", "SIM ejector tool"},
		WarrantyMonths: 6,
	},
	{
		Slug: "galaxy-a54-128", Title: "Galaxy A54 · 128 GB", FullTitle: "Samsung Galaxy A54 5G · 128 GB · Awesome Graphite",
		Category: "phones", Brand: "Samsung", Badge: "GRADE A", Tone: "green",
		Specs: []string{"Exynos 1380", "8 GB", "128 GB"}, Highlight: "Battery 97% · 6-month warranty",
		Price: 34500, MRP: 45000, Art: phoneArt("#0B3346", "#2A302C"), Stock: 3,
		GradeLabel: "GRADE A · LIKE NEW", Rating: 4.4, Reviews: 57,
		Colours: []c.Colour{{Name: "Awesome Graphite", Hex: "#2A302C"}},
		Description: []string{
			"Mid-range Samsung with an IP67 rating, a 120 Hz Super AMOLED screen and a 5,000 mAh battery at 97% health.",
			check40,
		},
		SpecTable: rows("Chip", "Exynos 1380", "Memory", "8 GB RAM", "Storage", "128 GB + microSD", "Display", "6.4\" Super AMOLED, 120 Hz",
			"Battery", "5,000 mAh, 97% health", "Condition", "Grade A · like new"),
		InTheBox:       []string{"Galaxy A54", "USB-C cable", "SIM ejector tool"},
		WarrantyMonths: 6,
	},
	{
		Slug: "redmi-note-13-pro-256", Title: "Redmi Note 13 Pro · 256 GB", FullTitle: "Xiaomi Redmi Note 13 Pro · 8 GB · 256 GB",
		Category: "phones", Brand: "Xiaomi", Badge: "GRADE A", Tone: "green",
		Specs: []string{"8 GB", "256 GB", "200 MP camera"}, Highlight: "Battery 98% · 6-month warranty",
		Price: 31000, MRP: 39000, Art: phoneArt("#3E7F5E", "#1F2226"), Stock: 4,
		GradeLabel: "GRADE A · LIKE NEW", Rating: 4.3, Reviews: 45,
		Colours: []c.Colour{{Name: "Midnight Black", Hex: "#1F2226"}},
		Description: []string{
			"Lots of phone for the money: a 200 MP main camera, a 1.5K 120 Hz AMOLED display and 67 W fast charging.",
			check40,
		},
		SpecTable: rows("Chip", "Snapdragon 7s Gen 2", "Memory", "8 GB RAM", "Storage", "256 GB", "Display", "6.67\" 1.5K AMOLED, 120 Hz",
			"Camera", "200 MP + 8 MP + 2 MP", "Battery", "5,100 mAh, 98% health, 67 W charging", "Condition", "Grade A · like new"),
		InTheBox:       []string{"Redmi Note 13 Pro", "67 W charger", "USB-C cable", "Case"},
		WarrantyMonths: 6,
	},
	{
		Slug: "oneplus-11-256", Title: "OnePlus 11 · 256 GB", FullTitle: "OnePlus 11 5G · 16 GB · 256 GB · Titan Black",
		Category: "phones", Brand: "OnePlus", Badge: "GRADE A", Tone: "green",
		Specs: []string{"Snapdragon 8 Gen 2", "16 GB", "256 GB"}, Highlight: "Battery 93% · 6-month warranty",
		Price: 58000, MRP: 82000, Art: phoneArt("#1F4A3A", "#2A302C"), Stock: 2,
		GradeLabel: "GRADE A · LIKE NEW", Rating: 4.6, Reviews: 39,
		Colours: []c.Colour{{Name: "Titan Black", Hex: "#2A302C"}},
		Description: []string{
			"Flagship speed with 16 GB RAM, Hasselblad-tuned cameras and 100 W SUPERVOOC charging that fills the battery in about 25 minutes.",
			check40,
		},
		SpecTable: rows("Chip", "Snapdragon 8 Gen 2", "Memory", "16 GB RAM", "Storage", "256 GB", "Display", "6.7\" QHD+ AMOLED, 120 Hz",
			"Camera", "50 MP + 48 MP + 32 MP telephoto", "Battery", "5,000 mAh, 93% health", "Condition", "Grade A · like new"),
		InTheBox:       []string{"OnePlus 11", "100 W charger", "USB-C cable", "Case"},
		WarrantyMonths: 6,
	},
	{
		Slug: "pixel-7-128", Title: "Pixel 7 · 128 GB", FullTitle: "Google Pixel 7 · 128 GB · Obsidian",
		Category: "phones", Brand: "Google", Badge: "GRADE B", Tone: "amber",
		Specs: []string{"Tensor G2", "128 GB", "Obsidian"}, Highlight: "Light scuffs on frame · 6-month warranty",
		Price: 41000, MRP: 62000, Art: phoneArt("#0B3346", "#1C2420"), Stock: 2,
		GradeLabel: "GRADE B · GOOD", Rating: 4.4, Reviews: 33,
		Colours: []c.Colour{{Name: "Obsidian", Hex: "#1C2420"}},
		Description: []string{
			"Clean Android with some of the best point-and-shoot photos on any phone. Grade B: light scuffs on the aluminium frame; the screen is perfect.",
			check40,
		},
		SpecTable: rows("Chip", "Google Tensor G2", "Memory", "8 GB RAM", "Storage", "128 GB", "Display", "6.3\" OLED, 90 Hz",
			"Camera", "50 MP + 12 MP ultra wide", "Battery health", "90%", "Condition", "Grade B · light scuffs"),
		InTheBox:       []string{"Pixel 7", "USB-C cable", "Quick Switch adapter"},
		WarrantyMonths: 6,
	},
	{
		Slug: "airpods-pro-2-open-box", Title: "AirPods Pro (2nd gen)", FullTitle: "Apple AirPods Pro (2nd generation) with USB-C case",
		Category: "audio", Brand: "Apple", Badge: "OPEN BOX", Tone: "ink",
		Specs: []string{"USB-C", "ANC"}, Highlight: "Open box · 6-month warranty",
		Price: 24500, MRP: 32000, Art: headphonesArt(partLight), Stock: 3,
		GradeLabel: "OPEN BOX · UNUSED", Rating: 4.7, Reviews: 58,
		Colours: []c.Colour{{Name: "White", Hex: "#F4F4F2"}},
		Description: []string{
			"Apple's best earbuds: strong noise cancelling, adaptive transparency and personalised spatial audio. Open box, unused, with all ear-tip sizes.",
		},
		SpecTable: rows("Chip", "Apple H2", "Noise cancelling", "Active, with Adaptive Audio", "Battery", "Up to 6 h (30 h with case)", "Case", "USB-C, MagSafe, speaker for Find My",
			"Condition", "Open box, unused"),
		InTheBox:       []string{"AirPods Pro", "MagSafe charging case (USB-C)", "Ear tips (XS, S, M, L)", "USB-C cable"},
		WarrantyMonths: 6,
	},
	{
		Slug: "apple-20w-usb-c-charger", Title: "20 W USB-C charger", FullTitle: "Apple 20 W USB-C power adapter",
		Category: "accessories", Brand: "Apple", Badge: "NEW", Tone: "ink",
		Specs: []string{"Apple original", "Fast charge"}, Highlight: "New, sealed",
		Price: 2600, MRP: 3500, Art: partArt(partLight), Stock: 15,
		GradeLabel: "NEW · SEALED", Rating: 4.7, Reviews: 204,
		Description: []string{
			"Original Apple 20 W USB-C adapter. Fast-charges an iPhone 8 or later to 50% in about 30 minutes with a USB-C to Lightning or USB-C cable.",
		},
		SpecTable:      rows("Output", "20 W USB-C Power Delivery", "Input", "100–240 V AC", "Compatibility", "iPhone 8 and later, iPad, AirPods"),
		InTheBox:       []string{"20 W USB-C power adapter"},
		WarrantyMonths: 6,
	},
	{
		Slug: "iphone-13-silicone-case", Title: "iPhone 13 silicone case", FullTitle: "iPhone 13 silicone case with microfibre lining",
		Category: "accessories", Brand: "Mobizilla", Badge: "NEW", Tone: "ink",
		Specs: []string{"Silicone", "MagSafe-ready"}, Highlight: "New",
		Price: 1200, MRP: 1800, Art: partArt(partBlue), Stock: 20,
		GradeLabel: "NEW", Rating: 4.3, Reviews: 47,
		Description: []string{
			"Soft-touch silicone case with a microfibre lining and raised edges around the screen and cameras. Works with MagSafe chargers.",
		},
		SpecTable:      rows("Fits", "iPhone 13", "Material", "Silicone, microfibre lining", "MagSafe", "Compatible"),
		InTheBox:       []string{"Case"},
		WarrantyMonths: 0,
	},
	{
		Slug: "iphone-11-lcd-screen", Title: "iPhone 11 LCD screen", FullTitle: "iPhone 11 original LCD screen assembly",
		Category: "parts", Brand: "Apple", Badge: "ORIGINAL", Tone: "green",
		Specs: []string{"Original", "with frame"}, Highlight: "Tested · 90-day warranty",
		Price: 7500, MRP: 9500, Art: partArt(partDark), Stock: 5,
		GradeLabel: "ORIGINAL · TESTED", Rating: 4.5, Reviews: 41,
		Description: []string{
			"Original Liquid Retina LCD assembly for iPhone 11 with frame. Tested for touch, backlight bleed and dead pixels.",
		},
		SpecTable:      rows("Fits", "iPhone 11 (A2221)", "Type", "Original LCD, with frame", "Tested", "Touch, backlight, dead pixels", "Warranty", "90 days"),
		InTheBox:       []string{"LCD screen assembly with frame", "Adhesive seal"},
		WarrantyMonths: 3,
	},
	{
		Slug: "galaxy-s21-battery", Title: "Galaxy S21 battery", FullTitle: "Galaxy S21 replacement battery (EB-BG991ABY)",
		Category: "parts", Brand: "Samsung", Badge: "NEW", Tone: "ink",
		Specs: []string{"4,000 mAh"}, Highlight: "New · 90-day warranty",
		Price: 2200, MRP: 3000, Art: partArt(partLight), Stock: 6,
		GradeLabel: "NEW", Rating: 4.4, Reviews: 22,
		Description: []string{
			"New 4,000 mAh battery for Galaxy S21. Fitting at our lab takes about 30 minutes and includes a new back-glass adhesive.",
		},
		SpecTable:      rows("Fits", "Galaxy S21 (SM-G991)", "Capacity", "4,000 mAh", "Cycles", "0 (new)", "Warranty", "90 days"),
		InTheBox:       []string{"Battery", "Adhesive strips"},
		WarrantyMonths: 3,
	},
	{
		Slug: "opening-pick-kit", Title: "Opening pick kit", FullTitle: "Phone opening kit: picks, spudger and suction cup",
		Category: "tools", Brand: "Mobizilla", Badge: "NEW", Tone: "ink",
		Specs: []string{"10 picks", "suction cup"}, Highlight: "New",
		Price: 650, MRP: 900, Art: partArt(partAmber), Stock: 25,
		GradeLabel: "NEW", Rating: 4.5, Reviews: 60,
		Description: []string{
			"Everything you need to open a glued phone safely: 10 thin plastic picks, a nylon spudger, a steel pry blade and a suction cup.",
		},
		SpecTable:      rows("Includes", "10 picks, spudger, pry blade, suction cup", "Material", "Plastic, nylon, stainless steel"),
		InTheBox:       []string{"10 opening picks", "Spudger", "Pry blade", "Suction cup"},
		WarrantyMonths: 0,
	},
}
