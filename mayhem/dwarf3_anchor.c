// Compiled with -gdwarf-3 and linked FIRST so the binary's first debug-info CU is DWARF 3 (SPEC §6.2
// item 10); Go's own objects carry DWARF 5, which Mayhem's triage tool can't read.
int mayhem_dwarf3_anchor = 1;
