#!/usr/bin/env bash
# store-acceptance.test.sh — guards store-acceptance.yml, the check that runs
# gctk's store acceptance cases and the fake gc's contract test on GitHub,
# against each change that would leave the check green while it runs none of
# the cases, and against a job that renames its check.
#
# Each case skips unless the variable gcbdtest.Asked reads asks for it, so a
# run that does not set that variable to the value Asked compares passes having
# run nothing, and so does a run filter that matches no case's name. The suite
# reads the variable and its value from Asked itself
# (services/gctk/internal/gcbd/gcbdtest/gcbdtest.go), so renaming it there
# fails this suite until the workflow sets the new name. The run filter must
# select the store acceptance cases and the contract test by the names the
# cases carry, and leave out the city's acceptance cases, which need the
# city's gc, and a test whose name only ends in Contract. bd and dolt are each
# installed from a download checked with sha256sum against a SHA-256 the step
# pins. The workflow holds no concurrency group, which a draft's run would
# share with the run of a ready head and cancel. No job and no step continues on error, and the test's line runs nothing
# after it, so the test's exit is the check's. No job sets name: or a matrix,
# since either renames its check, so the check can be required by a ruleset
# edit alone.
#
# Hermetic: reads store-acceptance.yml with Psych, the YAML parser Ruby ships,
# as action-pins.test.sh reads every workflow. Needs ruby.

set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WF="$HERE/store-acceptance.yml"
ASKED="$HERE/../../services/gctk/internal/gcbd/gcbdtest/gcbdtest.go"

[ -f "$WF" ] || { echo "store-acceptance.test.sh: cannot find store-acceptance.yml at $WF" >&2; exit 2; }
[ -f "$ASKED" ] || { echo "store-acceptance.test.sh: cannot find gcbdtest.go at $ASKED" >&2; exit 2; }
ruby -e 'require "psych"' 2>/dev/null \
    || { echo "store-acceptance.test.sh: needs ruby with Psych, its YAML parser, to read store-acceptance.yml" >&2; exit 2; }

# The check exits 0 when store-acceptance.yml holds every rule, 1 naming each
# rule it breaks, and 2 when it cannot read either file.
ruby - "$WF" "$ASKED" <<'RUBY'
require 'psych'

failures = []
fail_with = ->(msg) { failures << msg }
begin
  doc = Psych.safe_load(File.read(ARGV[0]), aliases: false)
  raise 'its top level is not a mapping' unless doc.is_a?(Hash)
rescue StandardError, Psych::Exception => e
  warn "store-acceptance.test.sh: cannot read store-acceptance.yml: #{e.message}"
  exit 2
end
asked = File.read(ARGV[1])[/^func Asked\(\) bool \{ return os\.Getenv\("(\w+)"\) == "([^"]*)" \}$/]
var, want = $1, $2
unless asked
  warn 'store-acceptance.test.sh: cannot read the variable and value gcbdtest.Asked compares'
  exit 2
end
hash = ->(v) { v.is_a?(Hash) ? v : {} }

fail_with.('the workflow must hold no concurrency group, since a draft\'s run would cancel the run of a ready head') if doc.key?('concurrency')

jobs = hash.(doc['jobs'])
fail_with.('store-acceptance.yml must have a job') if jobs.empty?
runs = []
jobs.each do |id, job|
  job = hash.(job)
  %w[name strategy].each do |k|
    fail_with.("job #{id} must not set #{k}:, which renames its check") if job.key?(k)
  end
  fail_with.("job #{id} must set no continue-on-error") if job.key?('continue-on-error')
  steps = Array(job['steps']).select { |s| s.is_a?(Hash) }
  steps.each_with_index do |s, i|
    fail_with.("step #{i + 1} of job #{id} must set no continue-on-error") if s.key?('continue-on-error')
  end
  env_of = ->(s) { hash.(doc['env']).merge(hash.(job['env'])).merge(hash.(s['env'])) }

  # Each tool is installed by a step that downloads it and checks the download
  # against a SHA-256 of 64 hex digits that the step's env pins.
  { 'dolt' => 'DOLT_SHA256', 'bd' => 'BD_SHA256' }.each do |tool, pin|
    installs = steps.select { |s| s['run'].to_s.include?("$#{pin}") }
    if installs.empty?
      fail_with.("job #{id} must install #{tool} in a step whose run checks its download against $#{pin}")
      next
    end
    installs.each do |s|
      fail_with.("#{pin} must be a SHA-256 of 64 hex digits, and is #{env_of.(s)[pin].inspect}") \
        unless env_of.(s)[pin].to_s.match?(/\A\h{64}\z/)
      fail_with.("the step that installs #{tool} must check the download with sha256sum -c") \
        unless s['run'].to_s.include?('sha256sum -c')
    end
  end

  # A test run is a line whose command, after any VAR=value words, is go test;
  # its arguments are the words after those two.
  job_runs = steps.flat_map do |s|
    s['run'].to_s.each_line.map do |line|
      words = line.split
      words.shift while words.first.to_s.match?(/\A\w+=/)
      [line.strip, words.drop(2), env_of.(s)] if words[0] == 'go' && words[1] == 'test'
    end.compact
  end
  runs.concat(job_runs)
end
fail_with.('store-acceptance.yml must run go test') if runs.empty?

runs.each do |line, args, env|
  set = env[var].to_s == want || line.match?(/(\A|\s)#{Regexp.escape(var)}=#{Regexp.escape(want)}\s/)
  fail_with.("the test run must set #{var}=#{want}, which gcbdtest.Asked reads, or every case skips, and its line is: #{line}") unless set
  rest = args.grep(/\A(\|\||&&|;|\||&)\z/)
  fail_with.("the test run's line must run nothing after it, and its line is: #{line}") unless rest.empty?
  i = args.index('-run')
  filter = i && args[i + 1].to_s.delete(%q("'))
  filter ||= args.map { |a| a[/\A-run=(.*)\z/, 1] }.compact.first.to_s.delete(%q("'))
  if filter.to_s.empty?
    fail_with.("the test run must select the cases with -run, and its line is: #{line}")
    next
  end
  begin
    re = Regexp.new(filter)
  rescue RegexpError => e
    fail_with.("the test run's filter #{filter} does not compile: #{e.message}")
    next
  end
  %w[TestStoreAcceptance TestStoreAcceptanceExit3 TestContract].each do |name|
    fail_with.("the test run's filter #{filter} must select #{name}") unless re.match?(name)
  end
  %w[TestCityAcceptance TestALanesFindingContract TestContractX].each do |name|
    fail_with.("the test run's filter #{filter} must leave out #{name}") if re.match?(name)
  end
end

failures.each { |f| warn "store-acceptance.test.sh: FAIL — #{f}" }
exit 1 unless failures.empty?
puts 'store-acceptance.test.sh: OK'
RUBY
