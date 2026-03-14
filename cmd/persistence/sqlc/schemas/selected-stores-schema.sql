drop table if exists selected_stores;

create table selected_stores
(
    app_user_id uuid         not null,
    store_name  varchar(200) not null,
    store_id    varchar(255) not null,
    is_active   boolean      not null default true,

    constraint fk_userId foreign key (app_user_id)
        references app_user (app_user_id)
        on delete cascade,

    constraint storeNameCheck check (store_name in ('woolworths', 'paknsave', 'newworld'))
);
