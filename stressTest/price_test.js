import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

const errorRate = new Rate('errors');

export const options = {
  stages: [
    { duration: '30s', target: 10 },
    { duration: '1m', target: 50 },
    { duration: '2m', target: 100 },
    { duration: '30s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],
    errors: ['rate<0.1'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:1324';

const payload = JSON.stringify({
  storeId: "480066",
  storeSku: "324762"
});

export default function () {
  const url = `${BASE_URL}/products/price`;
  
  const res = http.post(url, payload, {
    headers: {
      'Content-Type': 'application/json',
    },
  });

  const success = check(res, {
    'status is 200': (r) => r.status === 200,
    'response has price': (r) => r.json('price') !== undefined,
  });

  errorRate.add(!success);
  
  sleep(1);
}

export function handleSummary(data) {
  return {
    'stdout': textSummary(data, { indent: ' ', enableColors: true }),
    'stressTest/summary.json': JSON.stringify(data),
  };
}

function textSummary(data, opts) {
  const indent = opts.indent || '';
  const enableColors = opts.enableColors || false;
  
  let output = `${indent}Test Results\n`;
  output += `${indent}==============\n\n`;
  
  if (data.metrics.http_req_duration) {
    const duration = data.metrics.http_req_duration;
    output += `${indent}Request Duration:\n`;
    output += `${indent}  avg: ${duration.values.avg.toFixed(2)}ms\n`;
    output += `${indent}  p95: ${duration.values['p(95)'].toFixed(2)}ms\n`;
    output += `${indent}  max: ${duration.values.max.toFixed(2)}ms\n\n`;
  }
  
  if (data.metrics.http_reqs) {
    output += `${indent}Total Requests: ${data.metrics.http_reqs.values.count}\n`;
    output += `${indent}Request Rate: ${data.metrics.http_reqs.values.rate.toFixed(2)}/s\n\n`;
  }
  
  if (data.metrics.errors) {
    output += `${indent}Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%\n`;
  }
  
  return output;
}
