-- Database schema for Belize Holidays API

CREATE TABLE IF NOT EXISTS holidays (
    id SERIAL PRIMARY KEY,
    day VARCHAR(20) NOT NULL,
    date VARCHAR(50) NOT NULL,
    month INTEGER NOT NULL CHECK (month >= 1 AND month <= 12),
    day_of_month INTEGER NOT NULL CHECK (day_of_month >= 1 AND day_of_month <= 31),
    year INTEGER NOT NULL,
    occasion VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(year, month, day_of_month)
);

-- Create index for better query performance
CREATE INDEX IF NOT EXISTS idx_holidays_year_month ON holidays(year, month);
CREATE INDEX IF NOT EXISTS idx_holidays_date ON holidays(year, month, day_of_month);