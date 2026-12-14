#!/usr/bin/env ruby
# frozen_string_literal: true

require 'yaml'
require 'open3'

root = File.expand_path('../../helm', __dir__)

def render(chart, release, *args)
  output, status = Open3.capture2e('helm', 'template', release, chart, *args)
  raise output unless status.success?

  output.split(/^---\s*$/).map { |document| YAML.safe_load(document) }.compact
end

candidates = {
  'spring-jvm' => ['spring-boot', 'spring-jvm', ['-f', File.join(root, 'spring-boot', 'values-jvm.yaml')]],
  'spring-native' => ['spring-boot', 'spring-native', ['-f', File.join(root, 'spring-boot', 'values-native.yaml')]],
  'go-fiber' => ['go-fiber', 'go', []]
}.freeze

names = []
candidates.each do |candidate, (chart, tag, values)|
  docs = render(File.join(root, chart), candidate, *values)
  deploy = docs.find { |item| item['kind'] == 'Deployment' }
  service = docs.find { |item| item['kind'] == 'Service' }
  container = deploy.dig('spec', 'template', 'spec', 'containers').first
  expected = chart == 'go-fiber' ? '/readyz' : '/actuator/health/readiness'
  key = chart == 'go-fiber' ? 'go-database-url' : 'spring-database-url'
  raise "wrong image for #{candidate}" unless container['image'].end_with?(":#{tag}")
  raise "wrong readiness for #{candidate}" unless container.dig('readinessProbe', 'httpGet', 'path') == expected
  db = container['env'].find { |e| e['name'] == 'DATABASE_URL' }
  raise "wrong database URL for #{candidate}" unless db.dig('valueFrom', 'secretKeyRef', 'key') == key
  raise 'service selector mismatch' unless service.dig('spec', 'selector') == deploy.dig('spec', 'template', 'metadata', 'labels')
  raise 'k6 must be opt-in' if docs.any? { |item| item['kind'] == 'Job' }
  raise "changed resource name for #{candidate}" unless deploy.dig('metadata', 'name') == "#{candidate}-#{candidate}"
  raise "changed selector for #{candidate}" unless deploy.dig('spec', 'selector', 'matchLabels', 'app.kubernetes.io/name') == candidate
  names << deploy.dig('metadata', 'name')
end
raise 'deployment names must be distinct' unless names.uniq.size == 3

candidates.each do |candidate, (chart, _tag, values)|
  docs = render(File.join(root, chart), candidate, *values, '--set', 'k6.enabled=true', '--set', 'probes.readinessPath=/custom-ready', '--set', 'ingress.enabled=true', '--set', 'autoscaling.enabled=true')
  deploy = docs.find { |item| item['kind'] == 'Deployment' }
  job = docs.find { |item| item['kind'] == 'Job' }
  path = deploy.dig('spec', 'template', 'spec', 'containers', 0, 'readinessProbe', 'httpGet', 'path')
  env = job.dig('spec', 'template', 'spec', 'initContainers', 0, 'env')
  raise 'readiness path mismatch' unless path == '/custom-ready' && env.any? { |entry| entry['name'] == 'API_READINESS_PATH' && entry['value'] == path }
  raise 'missing optional resources' unless %w[Ingress HorizontalPodAutoscaler].all? { |kind| docs.any? { |item| item['kind'] == kind } }
  selectors = deploy.dig('spec', 'selector', 'matchLabels')
  job_labels = job.dig('spec', 'template', 'metadata', 'labels')
  raise 'k6 pod must not match API Service selector' if selectors.all? { |key, value| job_labels[key] == value }
end

puts 'All Helm charts: images, secrets, probes, selectors and optional resources passed.'
