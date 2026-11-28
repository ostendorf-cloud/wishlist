-- OIDC identities: the second way in, beside the own account.
--
-- A provider identity is the pair issuer and subject, never an email address or
-- a user name: both can be reassigned at the provider, the subject cannot. Each
-- row points at an owners row, so an OIDC login and an own account of the same
-- person are one owner, and a second owner is never created by a rename.
--
-- Nothing here touches lists, wishes or the guest side.

create table owner_identities (
    issuer   text   not null,
    subject  text   not null,
    owner_id bigint not null references owners (id) on delete cascade,

    created_at timestamptz not null default now(),

    primary key (issuer, subject),
    constraint owner_identities_not_empty check (length(issuer) > 0 and length(subject) > 0)
);

create index owner_identities_owner_idx on owner_identities (owner_id);
