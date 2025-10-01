INSERT INTO public.users (id,email,"password","name",avatar,bio,created_at) VALUES
	 ('5c1f0f99-0515-42b2-ba74-c95ec6b9e4ab'::uuid,'tests@example.com','$argon2id$v=19$m=65536,t=2,p=1$w2G5IhmLWUhrH9BeEradpQ$d8mMO3sdIgGxwg2IC7gmDFT/AQsNCDD/kRvs6K7CODc','Test User','','','2025-10-01 03:12:56.799435'),
	 ('a5dcc5da-ce8c-4786-97fd-515b3000a781'::uuid,'tes@example.com','$argon2id$v=19$m=65536,t=2,p=1$xcRTetnrXwuriA3X1FzKYQ$jeBu4PGyuXXcpJhPnWNgowGNtgVbUh0ZJfUSmuVR2Z0','Cegans','','','2025-10-01 06:30:25.917587');
