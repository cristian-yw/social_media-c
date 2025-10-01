
CREATE TABLE public.follows (
    id uuid DEFAULT gen_random_uuid () NOT NULL,
    follower_id uuid NOT NULL,
    following_id uuid NOT NULL,
    created_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
    CONSTRAINT follows_pkey PRIMARY KEY (id),
    CONSTRAINT unique_follow UNIQUE (follower_id, following_id)
);



ALTER TABLE public.follows
ADD CONSTRAINT fk_follower FOREIGN KEY (follower_id) REFERENCES public.users (id) ON DELETE CASCADE;

ALTER TABLE public.follows
ADD CONSTRAINT fk_following FOREIGN KEY (following_id) REFERENCES public.users (id) ON DELETE CASCADE;