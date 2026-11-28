ALTER TABLE otp
DROP CONSTRAINT fk_user_id_otp,
ADD CONSTRAINT fk_user_id_otp
FOREIGN KEY (user_id)
REFERENCES public.users(id)
ON DELETE CASCADE;