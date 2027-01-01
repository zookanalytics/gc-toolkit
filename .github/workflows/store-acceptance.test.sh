#!/usr/bin/env bash
# store-acceptance.test.sh — guards store-acceptance.yml, the check that runs
# gctk's store acceptance cases and the fake gc's contract test on GitHub: the
# events that run it, the one job and its id, the draft gate that is the job's
# whole if:, the concurrency group the job holds, and each part of the run
# whose change would leave the check green while it runs none of the cases.
#
# The events, the job's id, its if: and its concurrency group follow tests.yml's
# jobs, for the reasons tests.test.sh gives, so the check can be required by a
# ruleset edit alone.
#
# The run's parts: each case skips unless GCTK_STORE_ACCEPTANCE=1 asks for it,
# so a run without the variable passes having run nothing, and so does a run
# filter that matches no case's name. The run filter must select every store
# acceptance case and the contract test, by the names the cases carry, and
# must leave out the city's acceptance cases, which need the city's gc, and
# a test whose name only ends in Contract. The run covers ./... under
# services/gctk, so a package that gains a case is run with no list to keep.
# bd and dolt are each installed from a download checked against a SHA-256
# pinned in the step. Neither the job nor a step continues on error, and the
# test's line runs nothing after it, so the test's exit is the check's.
#
# Hermetic: reads store-acceptance.yml with Psych, the YAML parser Ruby ships,
# as action-pins.test.sh reads every workflow. Needs ruby.

set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WF="$HERE/store-acceptance.yml"

[ -f "$WF" ] || { echo "store-acceptance.test.sh: cannot find store-acceptance.yml at $WF" >&2; exit 2; }
ruby -e 'require "psych"' 2>/dev/null \
    || { echo "store-acceptance.test.sh: needs ruby with Psych, its YAML parser, to read store-acceptance.yml" >&2; exit 2; }

# The check exits 0 when store-acceptance.yml holds every rule, 1 naming each
# rule it breaks, and 2 when it cannot read the file. Psych reads the bare key
# on as true, as YAML 1.1 does, so the events are under either key.
ruby - "$WF" <<'RUBY'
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
hash = ->(v) { v.is_a?(Hash) ? v : {} }

events = hash.(doc[true] || doc['on'])
types = Array(hash.(events['pull_request'])['types'])
%w[opened synchronize reopened ready_for_review].each do |t|
  fail_with.("pull_request types must include '#{t}'") unless types.include?(t)
end
fail_with.('pull_request must run for main') unless Array(hash.(events['pull_request'])['branches']) == ['main']
fail_with.('a push to main must run the cases') unless Array(hash.(events['push'])['branches']) == ['main']
fail_with.('a manual dispatch must run the cases') unless events.key?('workflow_dispatch')

fail_with.('the workflow must hold no concurrency group, each job holds its own') if doc.key?('concurrency')

id = 'store-acceptance'
jobs = hash.(doc['jobs'])
fail_with.("store-acceptance.yml must have one job, #{id}, and has #{jobs.keys.inspect}") unless jobs.keys == [id]
job = hash.(jobs[id])
%w[name strategy].each do |k|
  fail_with.("job #{id} must not set #{k}:, which renames its check") if job.key?(k)
end
gate = "github.event_name != 'pull_request' || github.event.pull_request.draft == false"
fail_with.("job #{id}'s whole if: must be the draft gate, #{gate}, and is #{job['if'].inspect}") unless job['if'] == gate
group = "${{ github.workflow }}-#{id}-${{ github.ref }}"
conc = hash.(job['concurrency'])
fail_with.("job #{id}'s concurrency group must be #{group}") unless conc['group'] == group
fail_with.("job #{id}'s concurrency must cancel the run in progress") unless conc['cancel-in-progress'] == true

steps = Array(job['steps']).select { |s| s.is_a?(Hash) }
fail_with.("job #{id} must set no continue-on-error") if job.key?('continue-on-error')
steps.each_with_index do |s, i|
  fail_with.("step #{i + 1} of job #{id} must set no continue-on-error") if s.key?('continue-on-error')
end

setup = steps.select { |s| s['uses'].to_s.start_with?('actions/setup-go@') }
fail_with.("job #{id} must set up Go once, with actions/setup-go, and does #{setup.size} times") unless setup.size == 1
with = hash.(setup.first && setup.first['with'])
fail_with.('setup-go must take the Go release from go.mod, as go-version-file: go.mod') unless with['go-version-file'] == 'go.mod'
fail_with.("setup-go must name no go-version, which wins over go.mod's") if with.key?('go-version')

env_of = ->(s) { hash.(doc['env']).merge(hash.(job['env'])).merge(hash.(s['env'])) }

# Each tool is installed by a step that downloads it and checks the download
# against a SHA-256 of 64 hex digits that the step's env pins.
{ 'dolt' => 'DOLT_SHA256', 'bd' => 'BD_SHA256' }.each do |tool, var|
  installs = steps.select { |s| s['run'].to_s.include?("$#{var}") }
  if installs.empty?
    fail_with.("job #{id} must install #{tool} in a step whose run checks its download against $#{var}")
    next
  end
  installs.each do |s|
    fail_with.("#{var} must be a SHA-256 of 64 hex digits, and is #{env_of.(s)[var].inspect}") \
      unless env_of.(s)[var].to_s.match?(/\A\h{64}\z/)
    fail_with.("the step that installs #{tool} must check the download with sha256sum -c") \
      unless s['run'].to_s.include?('sha256sum -c')
  end
end

# A test run is a line whose command, after any VAR=value words, is go test;
# its arguments are the words after those two.
runs = steps.flat_map do |s|
  s['run'].to_s.each_line.map do |line|
    words = line.split
    words.shift while words.first.to_s.match?(/\A\w+=/)
    [s, line.strip, words.drop(2)] if words[0] == 'go' && words[1] == 'test'
  end.compact
end
fail_with.("job #{id} must run go test") if runs.empty?
runs.each do |s, line, args|
  asked = env_of.(s)['GCTK_STORE_ACCEPTANCE'].to_s == '1' || line.match?(/(\A|\s)GCTK_STORE_ACCEPTANCE=1\s/)
  fail_with.("the test run must set GCTK_STORE_ACCEPTANCE=1, or every case skips, and its line is: #{line}") unless asked
  fail_with.("the test run must run in services/gctk, and runs in #{s['working-directory'].inspect}") \
    unless s['working-directory'].to_s.sub(%r{\A\./}, '').chomp('/') == 'services/gctk'
  fail_with.("the test run must cover ./..., and its line is: #{line}") unless args.include?('./...')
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
