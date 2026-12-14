#!/usr/bin/env ruby
# frozen_string_literal: true

require 'yaml'
require 'open3'

chart = File.expand_path('../../helm/spring-vs-go-benchmark', __dir__)

def render(chart, *args)
  output, status = Open3.capture2e('helm', 'template', 'benchmark', chart, *args)
  raise output unless status.success?

  YAML.safe_load_stream(output).compact
end

%w[spring-jvm spring-native go].each do |candidate|
  docs = render(chart, '--set', "candidate=#{candidate}")
  deploy = docs.find { |item| item['kind'] == 'Deployment' }
  container = deploy.dig('spec', 'template', 'spec', 'containers').first
  expected = candidate == 'go' ? '/readyz' : '/actuator/health/readiness'
  raise "wrong image for #{candidate}" unless container['image'].end_with?(":#{candidate}")
  raise "wrong readiness for #{candidate}" unless container.dig('readinessProbe', 'httpGet', 'path') == expected
  raise 'k6 must be opt-in' if docs.any? { |item| item['kind'] == 'Job' }
end

docs = render(chart, '--set', 'candidate=go', '--set', 'k6.enabled=true', '--set', 'probes.readinessPath=/custom-ready', '--set', 'ingress.enabled=true', '--set', 'autoscaling.enabled=true')
deploy = docs.find { |item| item['kind'] == 'Deployment' }
job = docs.find { |item| item['kind'] == 'Job' }
path = deploy.dig('spec', 'template', 'spec', 'containers', 0, 'readinessProbe', 'httpGet', 'path')
env = job.dig('spec', 'template', 'spec', 'initContainers', 0, 'env')
raise 'readiness path mismatch' unless path == '/custom-ready' && env.any? { |entry| entry['name'] == 'API_READINESS_PATH' && entry['value'] == path }
raise 'missing optional resources' unless %w[Ingress HorizontalPodAutoscaler].all? { |kind| docs.any? { |item| item['kind'] == kind } }
selectors = deploy.dig('spec', 'selector', 'matchLabels')
job_labels = job.dig('spec', 'template', 'metadata', 'labels')
raise 'k6 pod must not match API Service selector' if selectors.all? { |key, value| job_labels[key] == value }

_, status = Open3.capture2e('helm', 'template', 'benchmark', chart, '--set', 'candidate=invalid')
raise 'invalid candidate accepted' if status.success?

puts 'Helm chart candidate, probes, optional resources and selector checks passed.'
