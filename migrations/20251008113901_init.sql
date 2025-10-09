-- +goose Up
-- +goose StatementBegin
create table region (
    id serial primary key,
    name varchar(255) not null
)

create table product (
    id serial primary key,
    name varchar(255) not null
)

create table product_price (
    id serial primary key,
    product_id int not null,
    region_id int not null,
    purchase_price int not null,
    sell_price int not null,
    discounted_price int not null,
    constraint fk_product FOREIGN key(product_id) references product(id) on delete cascade,
    constraint fk_region FOREIGN key(region_id) references region(id) on delete cascade
)

CREATE UNIQUE INDEX idx_product_region_unique ON product_price(product_id, region_id)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table product_price
drop table product
drop table region
-- +goose StatementEnd
