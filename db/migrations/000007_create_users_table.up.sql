-- public.users definition

-- Drop table

-- DROP TABLE public.users;

CREATE TABLE public.users (
    id uuid DEFAULT gen_random_uuid () NOT NULL,
    email varchar(255) NOT NULL,
    "password" varchar(255) NOT NULL,
    "name" varchar(255) NOT NULL,
    avatar varchar(255) NULL,
    bio text NULL,
    created_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
    CONSTRAINT users_email_key UNIQUE (email),
    CONSTRAINT users_pkey PRIMARY KEY (id)
);