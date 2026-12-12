// Package seed fills empty tables with the shop's catalogue, repair menu,
// trade-in price list and FAQs. Each group is seeded only if its table is empty.
package seed

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mobizilla/backend/internal/catalog"
)

func ip(v int) *int       { return &v }
func sp(v string) *string { return &v }

type repairService struct {
	Slug, Group, Kicker, Title, Summary, Duration string
	Price                                         *int
	Label                                         *string
	Featured                                      bool
}

var repairServices = []repairService{
	{"broken-glass", "screens", "GLASS", "Broken glass", "Cracked screen? We replace it fast with original parts for iPhone, Samsung, Xiaomi and more.", "45 min", ip(3500), nil, false},
	{"screen-replacement", "screens", "DISPLAY", "Screen replacement", "LCD, OLED and AMOLED replacements for major brands, tested and under warranty.", "1 h", ip(4500), nil, false},
	{"battery-replacement", "power", "POWER", "Battery replacement", "Battery draining fast? Same-day replacement with quality cells and safe removal.", "30 min", ip(1800), nil, false},
	{"back-glass", "screens", "GLASS", "Back glass / panel", "Laser-precise back replacement, wireless-charging ready, for iPhone, Samsung and more.", "Same day", ip(2500), nil, false},
	{"motherboard", "board", "BOARD", "Motherboard & IC-level repair", "Chip-level repairs on phones other shops can't fix, done with precision.", "2-3 days", ip(4000), nil, false},
	{"water-damage", "board", "BOARD", "Water damage", "Bring it in quickly: cleaning, corrosion removal, chip reflow and data protection.", "24 h", nil, sp("Free diagnosis"), false},
	{"camera-replacement", "screens", "CAMERA", "Camera replacement", "Blurry photos? Camera and lens replacement, Face ID and LiDAR diagnostics, flex repair.", "1 h", ip(2800), nil, false},
	{"academy", "training", "TRAINING", "Mobizilla Academy", "Hands-on repair training with 3D simulations, AI mentoring and interactive tools. Start or level up your career.", "8 weeks", nil, sp("[COURSE FEE]"), true},
}

type repairIssue struct {
	ID, Title string
	Price     *int
	Minutes   *int
	Label     *string
}

var repairIssues = []repairIssue{
	{"battery", "Dead or draining battery", ip(1800), ip(30), nil},
	{"cracked-screen", "Cracked screen", ip(3500), ip(45), nil},
	{"water-damage", "Water damage", nil, ip(1440), sp("free diagnosis")},
	{"power-button", "Faulty power button", ip(1200), ip(45), nil},
	{"ear-speaker", "Dead ear speaker", ip(1000), ip(30), nil},
	{"charging-port", "Broken charging port", ip(1200), ip(40), nil},
	{"microphone", "Microphone not working", ip(1100), ip(40), nil},
	{"home-button", "Faulty home button", ip(1000), ip(40), nil},
	{"camera", "Front or rear camera", ip(2800), ip(60), nil},
	{"something-else", "Something else", nil, nil, sp("we'll quote")},
}

var repairModels = map[string][]string{
	"Apple": {"iPhone 16 Pro Max", "iPhone 16 Pro", "iPhone 16 Plus", "iPhone 16", "iPhone 15 Pro Max", "iPhone 15 Pro", "iPhone 15 Plus", "iPhone 15",
		"iPhone 14 Pro Max", "iPhone 14 Pro", "iPhone 14 Plus", "iPhone 14", "iPhone 13 Pro Max", "iPhone 13 Pro", "iPhone 13", "iPhone 13 mini",
		"iPhone 12 Pro Max", "iPhone 12 Pro", "iPhone 12", "iPhone 12 mini", "iPhone 11 Pro Max", "iPhone 11 Pro", "iPhone 11",
		"iPhone XS Max", "iPhone XS", "iPhone XR", "iPhone X", "iPhone SE (2022)", "iPhone SE (2020)", "iPhone 8 Plus", "iPhone 8"},
	"Samsung": {"Galaxy S24 Ultra", "Galaxy S24+", "Galaxy S24", "Galaxy S23 Ultra", "Galaxy S23", "Galaxy S23 FE", "Galaxy S22 Ultra", "Galaxy S22",
		"Galaxy S21 Ultra", "Galaxy S21", "Galaxy S21 FE", "Galaxy Z Flip5", "Galaxy Z Fold5", "Galaxy A55", "Galaxy A54", "Galaxy A35", "Galaxy A34",
		"Galaxy A25", "Galaxy A15", "Galaxy M34", "Galaxy Note 20 Ultra"},
	"Xiaomi": {"Xiaomi 14", "Xiaomi 13T Pro", "Redmi Note 13 Pro+", "Redmi Note 13 Pro", "Redmi Note 13", "Redmi Note 12 Pro", "Redmi Note 12",
		"Redmi 13C", "Redmi 12", "Poco X6 Pro", "Poco F5"},
	"OnePlus":  {"OnePlus 12", "OnePlus 12R", "OnePlus 11", "OnePlus 10 Pro", "OnePlus Nord 3", "OnePlus Nord CE 3", "OnePlus Nord CE 3 Lite"},
	"Vivo":     {"Vivo X100 Pro", "Vivo V30", "Vivo V29", "Vivo V27", "Vivo Y36", "Vivo Y27", "Vivo T2"},
	"Oppo":     {"Oppo Reno 11", "Oppo Reno 10", "Oppo F25 Pro", "Oppo A79", "Oppo A78", "Oppo A58", "Oppo A18"},
	"Realme":   {"Realme 12 Pro+", "Realme 12 Pro", "Realme 11 Pro", "Realme C67", "Realme C55", "Realme Narzo 60"},
	"Google":   {"Pixel 8 Pro", "Pixel 8", "Pixel 7a", "Pixel 7 Pro", "Pixel 7", "Pixel 6a", "Pixel 6"},
	"Nokia":    {"Nokia G42", "Nokia G22", "Nokia C32", "Nokia X30"},
	"Motorola": {"Edge 50 Pro", "Edge 40", "Moto G84", "Moto G54", "Moto G34"},
	"Huawei":   {"Huawei P60 Pro", "Huawei Nova 11", "Huawei Nova Y90", "Huawei Nova 10"},
}

var faqs = [][2]string{
	{"How is my phone's price worked out?", "From its Nepal launch price, how old it is, its storage, how it looks, its battery health and any repairs it needs. The Sell page shows every deduction line by line, and the price you lock is what we pay, unless the phone doesn't match your answers."},
	{"Do I need the original box or bill?", "No. A box and bill are nice to have, but we buy phones without them. Bring a citizenship or national ID card so we can confirm the phone is yours, and sign out of iCloud or your Google account before handing it over."},
	{"What do Grade A and Grade B mean?", "Grade A looks close to new: no marks you can see at arm's length and a healthy battery. Grade B works perfectly but has light scratches or scuffs you'll notice up close, so it costs less. Both pass the same 40-point check and come with a warranty."},
	{"Can I exchange my old phone for a new one?", "Yes. Get a quote for your old phone, pick a checked phone from the shop, and pay only the difference. Your trade-in price is locked for 48 hours while you decide."},
	{"Is pickup really free?", "Yes, anywhere inside the Kathmandu Valley, for both trade-ins and repairs. We come at the slot you pick, check the device in front of you and pay on the spot. Outside the valley we can arrange a courier."},
}

func isEmpty(ctx context.Context, tx pgx.Tx, table string) (bool, error) {
	var exists bool
	// table is a constant from this file, never user input.
	err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM "+table+")").Scan(&exists)
	return !exists, err
}

// Run seeds every empty table group in one transaction.
func Run(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		steps := []struct {
			table string
			fn    func(context.Context, pgx.Tx) error
		}{
			{"products", seedProducts},
			{"faqs", seedFAQs},
			{"repair_services", seedRepairServices},
			{"repair_issues", seedRepairIssues},
			{"repair_models", seedRepairModels},
		}
		for _, s := range steps {
			empty, err := isEmpty(ctx, tx, s.table)
			if err != nil {
				return err
			}
			if !empty {
				continue
			}
			if err := s.fn(ctx, tx); err != nil {
				return fmt.Errorf("seed %s: %w", s.table, err)
			}
			log.Info("seeded", "table", s.table)
		}
		return nil
	})
}

func seedProducts(ctx context.Context, tx pgx.Tx) error {
	for i, p := range products {
		var image *string
		images := []string{}
		if p.Image != "" {
			image = &p.Image
			images = []string{p.Image}
		}
		colours := p.Colours
		if colours == nil {
			colours = []catalog.Colour{}
		}
		variants := p.Variants
		if variants == nil {
			variants = []catalog.Variant{}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO products
			(slug, title, full_title, category, brand, badge_label, badge_tone, specs, highlight, price_npr, mrp_npr, art, image,
			 stock, featured, sort_order, grade_label, rating, review_count, colours, variants, description, spec_table, in_the_box,
			 warranty_months, images, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,
			        now() - make_interval(hours => $27))`,
			p.Slug, p.Title, p.FullTitle, p.Category, p.Brand, p.Badge, p.Tone, p.Specs, p.Highlight, p.Price, p.MRP, p.Art, image,
			p.Stock, p.Featured, i+1, p.GradeLabel, p.Rating, p.Reviews, colours, variants, p.Description, p.SpecTable, p.InTheBox,
			p.WarrantyMonths, images, len(products)-i); err != nil {
			return fmt.Errorf("%s: %w", p.Slug, err)
		}
	}
	return nil
}

func seedFAQs(ctx context.Context, tx pgx.Tx) error {
	for i, f := range faqs {
		if _, err := tx.Exec(ctx, `INSERT INTO faqs (sort, q, a) VALUES ($1, $2, $3)`, i+1, f[0], f[1]); err != nil {
			return err
		}
	}
	return nil
}

func seedRepairServices(ctx context.Context, tx pgx.Tx) error {
	for i, s := range repairServices {
		if _, err := tx.Exec(ctx, `INSERT INTO repair_services (slug, grp, kicker, title, summary, duration, price_from_npr, price_label, featured, sort)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, s.Slug, s.Group, s.Kicker, s.Title, s.Summary, s.Duration, s.Price, s.Label, s.Featured, i+1); err != nil {
			return err
		}
	}
	return nil
}

func seedRepairIssues(ctx context.Context, tx pgx.Tx) error {
	for i, is := range repairIssues {
		if _, err := tx.Exec(ctx, `INSERT INTO repair_issues (id, title, price_from_npr, minutes, label, sort) VALUES ($1,$2,$3,$4,$5,$6)`,
			is.ID, is.Title, is.Price, is.Minutes, is.Label, i+1); err != nil {
			return err
		}
	}
	return nil
}

func seedRepairModels(ctx context.Context, tx pgx.Tx) error {
	for brand, names := range repairModels {
		for i, n := range names {
			if _, err := tx.Exec(ctx, `INSERT INTO repair_models (brand, name, sort) VALUES ($1,$2,$3)`, brand, n, i+1); err != nil {
				return err
			}
		}
	}
	return nil
}
