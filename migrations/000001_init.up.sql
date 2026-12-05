CREATE TABLE IF NOT EXISTS users (
  username TEXT UNIQUE PRIMARY KEY, 
  name TEXT NOT NULL,
  password_hash TEXT NOT NULL, 
  subscription VARCHAR(225) NOT NULL DEFAULT 'normal'
    CHECK (subscription IN ('normal' , 'paid' , 'super')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), 
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
)
