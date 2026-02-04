// Native fetch used

const BASE_URL = 'http://localhost:3001/api';

async function verify() {
    console.log('Starting Vendor verification...');

    // 1. Login
    console.log('1. Logging in...');
    const loginRes = await fetch(`${BASE_URL}/auth/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: 'admin@example.com', password: 'admin123' })
    });

    if (!loginRes.ok) {
        console.error('Login failed:', await loginRes.text());
        return;
    }

    const loginData = await loginRes.json();
    const token = loginData.token;
    console.log('Login successful.');

    // 2. Create Vendor
    console.log('2. Creating Vendor...');
    const newVendor = {
        name: 'Test Vendor Corp',
        taxId: '12345678',
        contactPerson: 'John Doe',
        email: 'john@vendor.com',
        phone: '0912345678',
        website: 'https://vendor.com'
    };

    const createRes = await fetch(`${BASE_URL}/vendors`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${token}`
        },
        body: JSON.stringify(newVendor)
    });

    if (!createRes.ok) {
        console.error('Create Vendor failed:', await createRes.text());
        return;
    }

    const createdVendor = await createRes.json();
    console.log('Vendor created:', createdVendor.id);

    // 3. Get Vendors List
    console.log('3. Fetching Vendors List...');
    const listRes = await fetch(`${BASE_URL}/vendors`, {
        headers: { 'Authorization': `Bearer ${token}` }
    });
    const list = await listRes.json();
    const found = list.find(v => v.id === createdVendor.id);
    if (found) {
        console.log('Vendor found in list:', found.name);
        if (found.taxId === '12345678') {
            console.log('Vendor data verified.');
        } else {
            console.error('Vendor data verification failed. TaxID mismatch.');
        }
    } else {
        console.error('Vendor not found in list.');
        return;
    }

    console.log('Vendor Verification Complete.');
}

verify();
