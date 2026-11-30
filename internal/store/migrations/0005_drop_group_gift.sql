-- Any guest can pool money for any wish, so the owner no longer marks a wish
-- as a group gift (owner decision 2026-11-30, issue 8).
--
-- A wish that carried the flag becomes an ordinary wish. No guest entry is
-- touched: the guest store keeps the pledges and the full claims of one wish
-- apart.

alter table wishes drop column group_gift;
