-- public.post definition

-- Drop table

-- DROP TABLE public.post;

CREATE TABLE public.post (
    id uuid DEFAULT gen_random_uuid () NOT NULL,
    user_id uuid NOT NULL,
    "content" varchar(500) NULL,
    image_url varchar(255) NULL,
    created_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
    CONSTRAINT post_pkey PRIMARY KEY (id)
);

-- public.post foreign keys

ALTER TABLE public.post
ADD CONSTRAINT fk_post_user FOREIGN KEY (user_id) REFERENCES public.users (id) ON DELETE CASCADE;