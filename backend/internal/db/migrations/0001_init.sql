-- Mobizilla initial schema. Money is integer NPR everywhere.

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name          text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    email         text NOT NULL CHECK (email = lower(email) AND char_length(email) BETWEEN 3 AND 254),
    phone         text NOT NULL CHECK (phone ~ '^9[678][0-9]{8}$'),
    password_hash text NOT NULL CHECK (password_hash LIKE '$argon2id$%'),
    created_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_email_key UNIQUE (email)
);

CREATE TABLE carts (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Only the SHA-256 of the session token is stored; the raw token lives in the cookie.
CREATE TABLE sessions (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    user_id    uuid REFERENCES users(id) ON DELETE CASCADE,
    cart_id    uuid REFERENCES carts(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TABLE products (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug            text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 100),
    title           text NOT NULL,
    full_title      text NOT NULL,
    category        text NOT NULL CHECK (category IN ('phones','laptops','audio','accessories','parts','tools')),
    brand           text NOT NULL,
    badge_label     text NOT NULL,
    badge_tone      text NOT NULL CHECK (badge_tone IN ('green','amber','ink')),
    specs           text[] NOT NULL DEFAULT '{}',
    highlight       text NOT NULL DEFAULT '',
    price_npr       integer NOT NULL CHECK (price_npr > 0),
    mrp_npr         integer NOT NULL CHECK (mrp_npr > 0),
    art             jsonb NOT NULL,
    image           text,
    stock           integer NOT NULL DEFAULT 0 CHECK (stock >= 0),
    featured        boolean NOT NULL DEFAULT false,
    sort_order      integer NOT NULL DEFAULT 0,
    grade_label     text NOT NULL DEFAULT '',
    rating          numeric(2,1) NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5),
    review_count    integer NOT NULL DEFAULT 0 CHECK (review_count >= 0),
    colours         jsonb NOT NULL DEFAULT '[]',
    variants        jsonb NOT NULL DEFAULT '[]',
    description     jsonb NOT NULL DEFAULT '[]',
    spec_table      jsonb NOT NULL DEFAULT '[]',
    in_the_box      jsonb NOT NULL DEFAULT '[]',
    warranty_months integer NOT NULL DEFAULT 0 CHECK (warranty_months >= 0),
    images          jsonb NOT NULL DEFAULT '[]',
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX products_category_idx ON products (category, sort_order);
CREATE INDEX products_featured_idx ON products (featured, sort_order);

CREATE TABLE faqs (
    id   serial PRIMARY KEY,
    sort integer NOT NULL,
    q    text NOT NULL,
    a    text NOT NULL
);

CREATE TABLE repair_services (
    slug           text PRIMARY KEY,
    grp            text NOT NULL CHECK (grp IN ('screens','power','board','training')),
    kicker         text NOT NULL,
    title          text NOT NULL,
    summary        text NOT NULL,
    duration       text NOT NULL,
    price_from_npr integer CHECK (price_from_npr > 0),
    price_label    text,
    featured       boolean NOT NULL DEFAULT false,
    sort           integer NOT NULL
);

CREATE TABLE repair_issues (
    id             text PRIMARY KEY CHECK (id ~ '^[a-z0-9-]{1,40}$'),
    title          text NOT NULL,
    price_from_npr integer CHECK (price_from_npr > 0),
    minutes        integer CHECK (minutes > 0),
    label          text,
    sort           integer NOT NULL
);

CREATE TABLE repair_models (
    brand text NOT NULL,
    name  text NOT NULL,
    sort  integer NOT NULL,
    PRIMARY KEY (brand, name)
);

CREATE TABLE repair_bookings (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    ref              text NOT NULL CHECK (ref ~ '^MZR-[2-9A-HJ-NP-Z]{6}$'),
    user_id          uuid REFERENCES users(id) ON DELETE SET NULL,
    brand            text NOT NULL,
    model            text NOT NULL,
    issues           text[] NOT NULL,
    notes            text NOT NULL DEFAULT '',
    mode             text NOT NULL CHECK (mode IN ('visit','pickup')),
    booking_date     date NOT NULL,
    time_slot        text NOT NULL DEFAULT '',
    name             text NOT NULL DEFAULT '',
    phone            text NOT NULL CHECK (phone ~ '^9[678][0-9]{8}$'),
    address          text NOT NULL DEFAULT '',
    parts_labour_npr integer NOT NULL,
    vat_npr          integer NOT NULL,
    total_npr        integer NOT NULL,
    needs_diagnosis  boolean NOT NULL,
    status           text NOT NULL DEFAULT 'booked',
    created_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT repair_bookings_ref_key UNIQUE (ref)
);

CREATE TABLE tradein_models (
    id    text PRIMARY KEY CHECK (id ~ '^[a-z0-9-]{1,60}$'),
    brand text NOT NULL,
    name  text NOT NULL,
    sort  integer NOT NULL
);

CREATE TABLE tradein_prices (
    model_id   text NOT NULL REFERENCES tradein_models(id) ON DELETE CASCADE,
    storage    text NOT NULL,
    up_to_npr  integer NOT NULL CHECK (up_to_npr > 0),
    sort       integer NOT NULL,
    PRIMARY KEY (model_id, storage)
);

CREATE TABLE tradein_requests (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    ref          text NOT NULL CHECK (ref ~ '^MZS-[2-9A-HJ-NP-Z]{6}$'),
    user_id      uuid REFERENCES users(id) ON DELETE SET NULL,
    model_id     text NOT NULL REFERENCES tradein_models(id),
    storage      text NOT NULL,
    condition    text NOT NULL CHECK (condition IN ('like_new','good','fair','cracked')),
    answers      jsonb,
    name         text NOT NULL,
    phone        text NOT NULL CHECK (phone ~ '^9[678][0-9]{8}$'),
    address      text NOT NULL,
    pickup_date  date NOT NULL,
    exchange     boolean NOT NULL DEFAULT false,
    min_npr      integer NOT NULL,
    max_npr      integer NOT NULL,
    locked_until timestamptz NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT tradein_requests_ref_key UNIQUE (ref)
);

CREATE TABLE cart_items (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    cart_id    uuid NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    variant_id text NOT NULL DEFAULT '',
    qty        integer NOT NULL CHECK (qty BETWEEN 1 AND 5),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT cart_items_unique_line UNIQUE (cart_id, product_id, variant_id)
);

CREATE TABLE orders (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    ref            text NOT NULL CHECK (ref ~ '^MZO-[2-9A-HJ-NP-Z]{6}$'),
    user_id        uuid REFERENCES users(id) ON DELETE SET NULL,
    name           text NOT NULL,
    phone          text NOT NULL CHECK (phone ~ '^9[678][0-9]{8}$'),
    email          text,
    address        text NOT NULL,
    city           text NOT NULL,
    payment_method text NOT NULL CHECK (payment_method IN ('cod','esewa','khalti','fonepay')),
    status         text NOT NULL CHECK (status IN ('pending_payment','confirmed','shipped','delivered','cancelled')),
    subtotal_npr   integer NOT NULL CHECK (subtotal_npr >= 0),
    delivery_npr   integer NOT NULL CHECK (delivery_npr >= 0),
    total_npr      integer NOT NULL CHECK (total_npr >= 0),
    created_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT orders_ref_key UNIQUE (ref)
);

CREATE TABLE order_items (
    id             bigserial PRIMARY KEY,
    order_id       uuid NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id     uuid NOT NULL REFERENCES products(id),
    variant_id     text NOT NULL DEFAULT '',
    title          text NOT NULL,
    variant_label  text NOT NULL DEFAULT '',
    unit_price_npr integer NOT NULL CHECK (unit_price_npr > 0),
    qty            integer NOT NULL CHECK (qty > 0),
    line_npr       integer NOT NULL CHECK (line_npr > 0)
);
CREATE INDEX order_items_order_id_idx ON order_items (order_id);
