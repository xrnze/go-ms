import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const READ_RATIO = parseFloat(__ENV.READ_RATIO) || 0.9;

export const options = {
	vus: parseInt(__ENV.VUS) || 20,
	duration: __ENV.DURATION || '30s',
	thresholds: {
		http_req_failed: ['rate<0.01'],
		http_req_duration: ['p(95)<500'],
	},
};

export default function () {
	if (Math.random() < READ_RATIO) {
		const res = http.get(`${BASE_URL}/api/items`);
		check(res, { 'GET status 200': (r) => r.status === 200 });
	} else {
		const payload = JSON.stringify({
			name: `item-${__VU}-${__ITER}`,
			description: 'load test item',
		});
		const res = http.post(`${BASE_URL}/api/items`, payload, {
			headers: { 'Content-Type': 'application/json' },
		});
		check(res, { 'POST status 201': (r) => r.status === 201 });
	}

	sleep(0.1);
}
