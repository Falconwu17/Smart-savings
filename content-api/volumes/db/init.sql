CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY ,
    username varchar(50) NOT NULL ,
    income float NOT NULL
);

CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY ,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount float NOT NULL ,
    category varchar(100) NOT NULL ,
    created_at timestamp NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS goals (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(100) NOT NULL,
    target FLOAT NOT NULL,
    current_amount FLOAT DEFAULT 0,
    due_date DATE,
    created_at TIMESTAMP DEFAULT NOW()
    );
CREATE TABLE IF NOT EXISTS payments (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    amount NUMERIC(10,2) NOT NULL,
    frequency VARCHAR(20) DEFAULT 'monthly',
    category VARCHAR(50),
    next_payment DATE
    );
CREATE TABLE IF NOT EXISTS expenses (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    note VARCHAR(255),
    amount NUMERIC(10,2) NOT NULL,
    category VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW()
    );
