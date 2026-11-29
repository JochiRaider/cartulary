// A test that launches Make or harness tools as a user would must not inherit
// the run context and presentation inputs of the unit that runs it. Importing
// this module first clears them for the test process and every child it starts.
for (const name of ["CARTULARY_TEST_TARGET", "VERBOSE", "CI_VERBOSE"]) delete process.env[name];
