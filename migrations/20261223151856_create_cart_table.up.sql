CREATE TABLE IF NOT EXISTS cart(
    id SERIAL,
    user_id INT NOT NULL,
    product_id INT NOT NULL,
    quantity INT NOT NULL,
    size VARCHAR(10) NOT NULL,
    color VARCHAR(20) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    constraint cart_pk PRIMARY KEY (id),
    constraint cart_user_fk 
    FOREIGN KEY (user_id)
    REFERENCES public.users(id)
);