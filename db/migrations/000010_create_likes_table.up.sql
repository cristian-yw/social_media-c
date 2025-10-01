-- public.likes definition

-- Drop table

-- DROP TABLE public.likes;

CREATE TABLE public.likes (
    id uuid DEFAULT gen_random_uuid () NOT NULL,
    user_id uuid NOT NULL,
    post_id uuid NOT NULL,
    created_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
    CONSTRAINT likes_pkey PRIMARY KEY (id),
    CONSTRAINT unique_like UNIQUE (user_id, post_id)
);

-- public.likes foreign keys

ALTER TABLE public.likes
ADD CONSTRAINT fk_like_post FOREIGN KEY (post_id) REFERENCES public.post (id) ON DELETE CASCADE;

ALTER TABLE public.likes
ADD CONSTRAINT fk_like_user FOREIGN KEY (user_id) REFERENCES public.users (id) ON DELETE CASCADE;