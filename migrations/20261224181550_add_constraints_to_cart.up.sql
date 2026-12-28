ALTER TABLE cart
DROP CONSTRAINT cart_user_fk;

ALTER TABLE cart
ADD CONSTRAINT cart_user_fk
FOREIGN KEY (user_id)
REFERENCES public.users(id)
ON DELETE CASCADE,
ADD CONSTRAINT fk_product_id_cart
FOREIGN KEY (product_id)
REFERENCES public.products(id)
ON DELETE CASCADE;