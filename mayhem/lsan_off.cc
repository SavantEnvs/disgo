// Disable LeakSanitizer at build time (ASan/UBSan stay active) — fleet policy, SPEC §6.2 item 15.
extern "C" int __lsan_is_turned_off() { return 1; }
