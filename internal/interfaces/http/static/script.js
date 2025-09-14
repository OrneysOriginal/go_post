async function getOrder() {
    const orderId = document.getElementById('orderId').value;
    if (!orderId) {
        alert('Please enter an order ID');
        return;
    }

    try {
        const response = await fetch(`/order?id=${orderId}`);
        if (!response.ok) {
            throw new Error('Order not found');
        }
        const order = await response.json();
        document.getElementById('result').textContent = JSON.stringify(order, null, 2);
    } catch (error) {
        document.getElementById('result').textContent = error.message;
    }
}