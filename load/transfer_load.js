import http from 'k6/http';
import { check } from 'k6';

export const options = {
  scenarios: {
    transfers: {
      executor: 'ramping-vus',
      startVUs: 1,
      stages: [
        { duration: '15s', target: 10 },
        { duration: '30s', target: 25 },
        { duration: '15s', target: 0 },
      ],
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<500', 'p(99)<1000'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://127.0.0.1:8161';
const SENDERS = (__ENV.SENDERS || 'rani,sari').split(',');
const BENEFICIARIES = (__ENV.BENEFICIARIES || 'dimas,tono').split(',');
const AMOUNT = Number(__ENV.AMOUNT_RP || '1');

export default function () {
  const id = `k6-${__VU}-${__ITER}-${Date.now()}`;
  const sender = SENDERS[(__VU + __ITER) % SENDERS.length];
  const beneficiary = BENEFICIARIES[(__VU + __ITER) % BENEFICIARIES.length];

  const payload = JSON.stringify({
    transfer_id: id,
    amount_rp: AMOUNT,
    sender,
    beneficiary,
  });

  const res = http.post(`${BASE_URL}/transfers`, payload, {
    headers: {
      'Content-Type': 'application/json',
      'Idempotency-Key': id,
    },
  });

  check(res, {
    'accepted (202)': (r) => r.status === 202,
  });
}
