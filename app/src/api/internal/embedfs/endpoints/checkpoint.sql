-- Perhaps just flush?
-- https://ducklake.select/2026/04/02/data-inlining-in-ducklake/
-- CHECKPOINT lake
CALL ducklake_flush_inlined_data('lake');