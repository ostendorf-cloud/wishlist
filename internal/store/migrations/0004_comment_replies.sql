-- The owner answers a guest's comment, and only that guest reads the answer.
--
-- reply_to points at the comment an owner's reply answers. It is null for a
-- guest's own comment. A reply without a parent is read by nobody on the guest
-- side, so a missing link can only hide an answer, never widen who sees it.
-- Deleting the guest's comment deletes the answer with it.
--
-- Nothing here touches lists or wishes.

alter table comments
    add column reply_to bigint references comments (id) on delete cascade;

create index comments_reply_to_idx on comments (reply_to);
