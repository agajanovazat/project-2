
create table users(
    "id" serial primary key,
    "name" varchar(75) not null,
    "email" varchar(100) not null,
    "password" varchar(100) not null,
    "created_at" timestamp default now(),
    "updated_at" timestamp default now(),
    unique("email")
);

create table tasks(
    "id" serial primary key,
    "user_id" int not null,
    "title" varchar(100) not null,
    "description" text,
    "status" varchar(50) default 'Pending',
    "due_date" timestamp,
    "created_at" timestamp default now(),
    "updated_at" timestamp default now(),
    constraint fk_users_user_id
    foreign key("user_id")
    references users("id")
    on delete cascade
    on update cascade
);

create database mmmy_db;
\c mmmy_db;

create role mmmy_user with login password 'mmmy_password';


grant all privileges on database mmmy_db to mmmy_user;

grant all privileges on all tables in schema public to mmmy_user;

grant all privileges on all sequences in schema public to mmmy_user;

