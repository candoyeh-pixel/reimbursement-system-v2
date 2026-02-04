// Native fetch used

const BASE_URL = 'http://localhost:3001/api';

async function verify() {
    console.log('Starting verification...');

    // 1. Login
    console.log('1. Logging in...');
    const loginRes = await fetch(`${BASE_URL}/auth/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: 'admin@example.com', password: 'admin123' }) // Using default seed credentials
    });

    if (!loginRes.ok) {
        console.error('Login failed:', await loginRes.text());
        return;
    }

    const loginData = await loginRes.json();
    const token = loginData.token;
    console.log('Login successful. Token obtained.');

    // 2. Create Claim
    console.log('2. Creating Claim...');
    const newClaim = {
        type: 'employee',
        payee: 'Test Payee',
        date: new Date().toISOString(),
        description: 'Test Claim Description',
        amount: 500,
        status: 'pending_approval',
        lineItems: [
            { description: 'Item 1', amount: 200, category: '餐費' },
            { description: 'Item 2', amount: 300, category: '交通費' }
        ]
    };

    const createRes = await fetch(`${BASE_URL}/claims`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${token}`
        },
        body: JSON.stringify(newClaim)
    });

    if (!createRes.ok) {
        console.error('Create Claim failed:', await createRes.text());
        return;
    }

    const createdClaim = await createRes.json();
    console.log('Claim created:', createdClaim.id);

    // 3. Get Claims List
    console.log('3. Fetching Claims List...');
    const listRes = await fetch(`${BASE_URL}/claims`, {
        headers: { 'Authorization': `Bearer ${token}` }
    });
    const list = await listRes.json();
    const found = list.find(c => c.id === createdClaim.id);
    if (found) {
        console.log('Claim found in list.');
    } else {
        console.error('Claim not found in list.');
        return;
    }

    // 4. Get Claim Details
    console.log('4. Fetching Claim Details...');
    const detailRes = await fetch(`${BASE_URL}/claims/${createdClaim.id}`, {
        headers: { 'Authorization': `Bearer ${token}` }
    });
    const detail = await detailRes.json();

    if (detail.lineItems && detail.lineItems.length === 2) {
        console.log('Line items verified:', detail.lineItems.length);
    } else {
        console.error('Line items verification failed. Expected 2, got:', detail.lineItems ? detail.lineItems.length : 0);
        console.log('Detail:', JSON.stringify(detail, null, 2));
    }

    // 5. Update Status
    console.log('5. Approving Claim...');
    const updateRes = await fetch(`${BASE_URL}/claims/${createdClaim.id}/status`, {
        method: 'PATCH',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${token}`
        },
        body: JSON.stringify({ status: 'approved', note: 'Approved via verification script' })
    });

    if (updateRes.ok) {
        console.log('Claim approved via API.');
    } else {
        console.error('Update status failed:', await updateRes.text());
    }

    console.log('Verification Complete.');
}

verify();
