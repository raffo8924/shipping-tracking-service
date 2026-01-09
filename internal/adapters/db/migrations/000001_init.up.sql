create table vessel (
                        id uuid primary key,
                        name text not null,
                        capacity int not null,
                        current_lat numeric(9,6),
                        current_lng numeric(9,6),
                        created_at timestamptz not null default now(),
                        updated_at timestamptz,
                        remove_at  timestamptz,
                        created_by varchar(255),
                        updated_by varchar(255),
                        removed_by varchar(255),
                        removed boolean not null default false
);

create index idx_vessel_active_name
    on vessel (name)
    where removed = false;

create table cargo_status (
                              code text primary key,
                              name text not null,
                              is_terminal boolean not null default false,
                              is_active boolean not null default true,
                              created_at timestamptz not null default now(),
                              updated_at timestamptz,
                              remove_at  timestamptz,
                              created_by varchar(255),
                              updated_by varchar(255),
                              removed_by varchar(255),
                              removed boolean not null default false
);

create index idx_cargo_status_active
    on cargo_status (is_active)
    where removed = false;

create index idx_cargo_status_terminal
    on cargo_status (is_terminal)
    where removed = false;

create table cargo_transition_reason (
                                         code text primary key,
                                         name text not null,
                                         description text,
                                         created_at timestamptz not null default now(),
                                         updated_at timestamptz,
                                         remove_at  timestamptz,
                                         created_by varchar(255),
                                         updated_by varchar(255),
                                         removed_by varchar(255),
                                         removed boolean not null default false
);

create index idx_reason_active
    on cargo_transition_reason (code)
    where removed = false;

create table cargo_status_transition (
                                         from_status_code text not null references cargo_status(code),
                                         to_status_code   text not null references cargo_status(code),
                                         reason_code text null references cargo_transition_reason(code),
                                         created_at timestamptz not null default now(),
                                         updated_at timestamptz,
                                         remove_at  timestamptz,
                                         created_by varchar(255),
                                         updated_by varchar(255),
                                         removed_by varchar(255),
                                         removed boolean not null default false
);

create unique index uq_transition_with_reason
    on cargo_status_transition(from_status_code, to_status_code, reason_code)
    where reason_code is not null;

create unique index uq_transition_without_reason
    on cargo_status_transition(from_status_code, to_status_code)
    where reason_code is null;

create table cargo (
                       id uuid primary key,
                       reference text not null,
                       description text,
                       vessel_id uuid not null references vessel(id),
                       status_code text references cargo_status(code),
                       created_at timestamptz not null default now(),
                       updated_at timestamptz,
                       remove_at  timestamptz,
                       created_by varchar(255),
                       updated_by varchar(255),
                       removed_by varchar(255),
                       removed boolean not null default false
);

CREATE UNIQUE INDEX ux_cargo_reference_active
    ON cargo (reference)
    WHERE removed = false;

create index idx_cargo_active_reference
    on cargo (reference)
    where removed = false;

create index idx_cargo_active_status
    on cargo (status_code)
    where removed = false;

create index idx_cargo_active_vessel
    on cargo (vessel_id)
    where removed = false;

create index idx_cargo_active_created_at
    on cargo (created_at desc)
    where removed = false;

create table cargo_tracking_event (
                                      id uuid primary key,
                                      cargo_id uuid not null references cargo(id) on delete cascade,
                                      from_status_code text references cargo_status(code),
                                      to_status_code   text not null references cargo_status(code),
                                      reason_code text references cargo_transition_reason(code),
                                      note text,
                                      created_at timestamptz not null default now(),
                                      updated_at timestamptz,
                                      remove_at  timestamptz,
                                      created_by varchar(255),
                                      updated_by varchar(255),
                                      removed_by varchar(255),
                                      removed boolean not null default false
);

create index idx_tracking_active_cargo_time
    on cargo_tracking_event (cargo_id, created_at desc)
    where removed = false;

create index idx_tracking_active_to_status
    on cargo_tracking_event (to_status_code)
    where removed = false;

create index idx_tracking_active_reason
    on cargo_tracking_event (reason_code)
    where removed = false;


CREATE TABLE IF NOT EXISTS cargo_events (
                                            id              uuid PRIMARY KEY,
                                            cargo_id         uuid NOT NULL REFERENCES cargo(id) ON DELETE CASCADE,
    old_status_code  text REFERENCES cargo_status(code),
    new_status_code  text NOT NULL REFERENCES cargo_status(code),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz,
    remove_at        timestamptz,
    created_by       varchar(255),
    updated_by       varchar(255),
    removed_by       varchar(255),
    removed          boolean NOT NULL DEFAULT false
    );

-- Constraint: avoid "no-op" events (old == new). Allows old_status_code NULL.
ALTER TABLE cargo_events
    ADD CONSTRAINT chk_cargo_events_status_change
        CHECK (
            old_status_code IS NULL
                OR old_status_code IS DISTINCT FROM new_status_code
    );

-- Indexes
-- 1) Queries by cargo_id (history per cargo)
CREATE INDEX IF NOT EXISTS idx_cargo_events_cargo_id
    ON cargo_events (cargo_id);

-- 2) Timeline / audit queries by time
CREATE INDEX IF NOT EXISTS idx_cargo_events_created_at
    ON cargo_events (created_at);

-- 3) Active (not removed) events per cargo, ordered by created_at
CREATE INDEX IF NOT EXISTS idx_cargo_events_active
    ON cargo_events (cargo_id, created_at)
    WHERE removed = false;

insert into cargo_status (code, name, is_terminal)
values
    ('PENDING',                'Pending', false),
    ('IN_TRANSIT',             'In transit', false),
    ('AT_DISTRIBUTION_CENTER', 'At distribution center', false),
    ('OUT_FOR_DELIVERY',       'Out for delivery', false),
    ('DELIVERY_ATTEMPTED',     'Delivery attempted', false),
    ('CONTACTED_CUSTOMER',     'Contacted customer', false),
    ('DELIVER_TO_DEPOT',       'Deliver to depot', false),
    ('UNREACHABLE_CUSTOMER',   'Customer unreachable', false),
    ('RETURN_TO_CENTER',       'Return to distribution center', false),
    ('DELIVERED',              'Delivered', true)
    on conflict (code) do nothing;

insert into cargo_transition_reason (code, name, description)
values
    ('NOT_HOME_CONTACTED',   'Not home (contacted)',   'Courier could not deliver, contacted customer and agreed alternate drop-off.'),
    ('NOT_HOME_UNREACHABLE', 'Not home (unreachable)', 'Courier could not deliver and could not reach customer by any channel.')
    on conflict (code) do nothing;

insert into cargo_status_transition (from_status_code, to_status_code, reason_code)
values
    ('PENDING',                'IN_TRANSIT',             null),
    ('IN_TRANSIT',             'AT_DISTRIBUTION_CENTER', null),
    ('AT_DISTRIBUTION_CENTER', 'OUT_FOR_DELIVERY',       null),

    -- happy path
    ('OUT_FOR_DELIVERY',       'DELIVERED',              null),
    ('OUT_FOR_DELIVERY',       'DELIVERY_ATTEMPTED',     null),

    -- move to depot
    ('DELIVERY_ATTEMPTED',     'CONTACTED_CUSTOMER',     'NOT_HOME_CONTACTED'),
    ('CONTACTED_CUSTOMER',     'DELIVER_TO_DEPOT',       null),
    ('DELIVER_TO_DEPOT',       'DELIVERED',              null),

    -- return to center
    ('DELIVERY_ATTEMPTED',     'UNREACHABLE_CUSTOMER',   'NOT_HOME_UNREACHABLE'),
    ('UNREACHABLE_CUSTOMER',   'RETURN_TO_CENTER',       'NOT_HOME_UNREACHABLE'),
    ('RETURN_TO_CENTER',       'OUT_FOR_DELIVERY',       null)
    on conflict do nothing;
