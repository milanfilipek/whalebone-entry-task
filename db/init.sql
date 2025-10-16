CREATE TABLE IF NOT EXISTS owners (
    id SERIAL PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL
);


CREATE TYPE device_type AS ENUM ('pc','laptop','mobil');
CREATE TYPE os_type AS ENUM ('win','lin','macOS','iOS','android');


CREATE TABLE IF NOT EXISTS devices (
    id SERIAL PRIMARY KEY,
    hostname TEXT NOT NULL UNIQUE,
    device_type device_type NOT NULL,
    os_type os_type NOT NULL,
    owner_id INTEGER NOT NULL REFERENCES owners(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

INSERT INTO owners (first_name, last_name) VALUES ('John', 'Doe');
INSERT INTO devices (hostname, device_type, os_type, owner_id) VALUES ('host-01', 'pc', 'win', 1);