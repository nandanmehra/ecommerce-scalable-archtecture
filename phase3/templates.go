package main

import (
	"net/http"
)

func serveIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>E-Commerce Store</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <div class="container">
        <header>
            <h1>🛍️ E-Commerce Store</h1>
            <nav>
                <a href="/">Home</a>
                <a href="/cart">Cart (<span id="cart-count">0</span>)</a>
                <a href="/orders">My Orders</a>
            </nav>
        </header>
        
        <div id="products-container" class="loading">Loading products...</div>
    </div>

    <script>
        let cart = JSON.parse(localStorage.getItem('cart') || '[]');
        const userId = localStorage.getItem('userId') || 'user_' + Math.random().toString(36).substr(2, 9);
        localStorage.setItem('userId', userId);

        function updateCartCount() {
            const count = cart.reduce((sum, item) => sum + item.quantity, 0);
            document.getElementById('cart-count').textContent = count;
        }

        function addToCart(product) {
            const existingItem = cart.find(item => item.product_id === product.id);
            if (existingItem) {
                existingItem.quantity++;
            } else {
                cart.push({
                    product_id: product.id,
                    name: product.name,
                    price: product.price,
                    image_url: product.image_url,
                    quantity: 1
                });
            }
            localStorage.setItem('cart', JSON.stringify(cart));
            updateCartCount();
            alert('Added to cart!');
        }

        async function loadProducts() {
            try {
                const response = await fetch('/api/products');
                const products = await response.json();
                
                const container = document.getElementById('products-container');
                if (products.length === 0) {
                    container.innerHTML = '<div class="empty-state"><h2>No products available</h2></div>';
                    return;
                }

                container.innerHTML = '<div class="products-grid"></div>';
                const grid = container.querySelector('.products-grid');

                products.forEach(product => {
                    const card = document.createElement('div');
                    card.className = 'product-card';
                    const productJson = JSON.stringify(product).replace(/"/g, '&quot;');
                    const disabled = product.stock === 0 ? 'disabled' : '';
                    const buttonText = product.stock === 0 ? 'Out of Stock' : 'Add to Cart';
                    card.innerHTML = 
                        '<img src="' + product.image_url + '" alt="' + product.name + '" class="product-image">' +
                        '<div class="product-name">' + product.name + '</div>' +
                        '<div class="product-description">' + product.description + '</div>' +
                        '<div class="product-price">$' + product.price.toFixed(2) + '</div>' +
                        '<div class="product-stock">Stock: ' + product.stock + '</div>' +
                        '<button class="btn" onclick="addToCart(' + productJson + ')" ' + disabled + '>' +
                        buttonText + '</button>';
                    grid.appendChild(card);
                });
            } catch (error) {
                document.getElementById('products-container').innerHTML = 
                    '<div class="error">Failed to load products. Please try again later.</div>';
            }
        }

        updateCartCount();
        loadProducts();
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

func serveCart(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Shopping Cart</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <div class="container">
        <header>
            <h1>🛍️ E-Commerce Store</h1>
            <nav>
                <a href="/">Home</a>
                <a href="/cart">Cart (<span id="cart-count">0</span>)</a>
                <a href="/orders">My Orders</a>
            </nav>
        </header>
        
        <div class="cart-container">
            <h2 style="margin-bottom: 20px;">Shopping Cart</h2>
            <div id="cart-items"></div>
            <div class="cart-total">
                <div class="total-label">Total:</div>
                <div class="total-amount" id="total">$0.00</div>
            </div>
            <button class="btn" onclick="checkout()" style="margin-top: 20px;">Proceed to Checkout</button>
        </div>
    </div>

    <script>
        let cart = JSON.parse(localStorage.getItem('cart') || '[]');

        function updateCartCount() {
            const count = cart.reduce((sum, item) => sum + item.quantity, 0);
            document.getElementById('cart-count').textContent = count;
        }

        function updateCart() {
            const container = document.getElementById('cart-items');
            const totalEl = document.getElementById('total');

            if (cart.length === 0) {
                container.innerHTML = '<div class="empty-state"><h2>Your cart is empty</h2><p><a href="/">Continue Shopping</a></p></div>';
                totalEl.textContent = '$0.00';
                return;
            }

            let total = 0;
            container.innerHTML = '';

            cart.forEach((item, index) => {
                const itemTotal = item.price * item.quantity;
                total += itemTotal;

                const itemDiv = document.createElement('div');
                itemDiv.className = 'cart-item';
                itemDiv.innerHTML = 
                    '<img src="' + item.image_url + '" alt="' + item.name + '" class="cart-item-image">' +
                    '<div class="cart-item-details">' +
                        '<div class="cart-item-name">' + item.name + '</div>' +
                        '<div class="cart-item-price">$' + item.price.toFixed(2) + '</div>' +
                        '<div class="quantity-control">' +
                            '<button class="quantity-btn" onclick="updateQuantity(' + index + ', -1)">-</button>' +
                            '<span class="quantity">' + item.quantity + '</span>' +
                            '<button class="quantity-btn" onclick="updateQuantity(' + index + ', 1)">+</button>' +
                        '</div>' +
                    '</div>' +
                    '<button class="remove-btn" onclick="removeItem(' + index + ')">Remove</button>';
                container.appendChild(itemDiv);
            });

            totalEl.textContent = '$' + total.toFixed(2);
        }

        function updateQuantity(index, change) {
            cart[index].quantity += change;
            if (cart[index].quantity <= 0) {
                cart.splice(index, 1);
            }
            localStorage.setItem('cart', JSON.stringify(cart));
            updateCart();
            updateCartCount();
        }

        function removeItem(index) {
            cart.splice(index, 1);
            localStorage.setItem('cart', JSON.stringify(cart));
            updateCart();
            updateCartCount();
        }

        function checkout() {
            if (cart.length === 0) {
                alert('Your cart is empty!');
                return;
            }
            window.location.href = '/checkout';
        }

        updateCartCount();
        updateCart();
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

func serveCheckout(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Checkout</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <div class="container">
        <header>
            <h1>🛍️ E-Commerce Store</h1>
            <nav>
                <a href="/">Home</a>
                <a href="/cart">Cart (<span id="cart-count">0</span>)</a>
                <a href="/orders">My Orders</a>
            </nav>
        </header>
        
        <div class="checkout-form">
            <h2 style="margin-bottom: 20px;">Checkout</h2>
            <div id="message"></div>
            <div class="order-summary" id="order-summary"></div>
            <form id="checkout-form" onsubmit="submitOrder(event)">
                <div class="form-group">
                    <label>Name</label>
                    <input type="text" name="name" required>
                </div>
                <div class="form-group">
                    <label>Email</label>
                    <input type="email" name="email" required>
                </div>
                <div class="form-group">
                    <label>Address</label>
                    <input type="text" name="address" required>
                </div>
                <div class="form-group">
                    <label>City</label>
                    <input type="text" name="city" required>
                </div>
                <div class="form-group">
                    <label>Zip Code</label>
                    <input type="text" name="zip" required>
                </div>
                <button type="submit" class="btn">Place Order</button>
            </form>
        </div>
    </div>

    <script>
        let cart = JSON.parse(localStorage.getItem('cart') || '[]');
        const userId = localStorage.getItem('userId') || 'user_' + Math.random().toString(36).substr(2, 9);
        localStorage.setItem('userId', userId);

        function updateCartCount() {
            const count = cart.reduce((sum, item) => sum + item.quantity, 0);
            document.getElementById('cart-count').textContent = count;
        }

        function updateOrderSummary() {
            const summary = document.getElementById('order-summary');
            let total = 0;

            if (cart.length === 0) {
                summary.innerHTML = '<p>Your cart is empty. <a href="/">Continue Shopping</a></p>';
                return;
            }

            let html = '<h3 style="margin-bottom: 15px;">Order Summary</h3>';
            cart.forEach(item => {
                const itemTotal = item.price * item.quantity;
                total += itemTotal;
                html += 
                    '<div class="order-item">' +
                        '<span>' + item.name + ' x ' + item.quantity + '</span>' +
                        '<span>$' + itemTotal.toFixed(2) + '</span>' +
                    '</div>';
            });
            html += 
                '<div class="order-item" style="font-weight: bold; font-size: 1.2em; margin-top: 10px; padding-top: 10px; border-top: 2px solid #ddd;">' +
                    '<span>Total</span>' +
                    '<span>$' + total.toFixed(2) + '</span>' +
                '</div>';
            summary.innerHTML = html;
        }

        async function submitOrder(e) {
            e.preventDefault();
            
            if (cart.length === 0) {
                document.getElementById('message').innerHTML = 
                    '<div class="error">Your cart is empty!</div>';
                return;
            }

            const messageEl = document.getElementById('message');
            messageEl.innerHTML = '<div class="loading">Processing order...</div>';

            try {
                const response = await fetch('/api/orders', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        user_id: userId,
                        items: cart.map(item => ({
                            product_id: item.product_id,
                            name: item.name,
                            price: item.price,
                            quantity: item.quantity,
                            image_url: item.image_url
                        }))
                    })
                });

                const result = await response.json();
                
                if (response.ok) {
                    messageEl.innerHTML = '<div class="success">Order placed successfully! Redirecting...</div>';
                    localStorage.removeItem('cart');
                    cart = [];
                    updateCartCount();
                    setTimeout(() => {
                        window.location.href = '/orders';
                    }, 2000);
                } else {
                    messageEl.innerHTML = '<div class="error">Failed to place order. Please try again.</div>';
                }
            } catch (error) {
                messageEl.innerHTML = '<div class="error">Network error. Please try again.</div>';
            }
        }

        updateCartCount();
        updateOrderSummary();
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

func serveOrders(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>My Orders</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <div class="container">
        <header>
            <h1>🛍️ E-Commerce Store</h1>
            <nav>
                <a href="/">Home</a>
                <a href="/cart">Cart (<span id="cart-count">0</span>)</a>
                <a href="/orders">My Orders</a>
            </nav>
        </header>
        
        <div class="orders-list">
            <h2 style="margin-bottom: 20px;">My Orders</h2>
            <div id="orders-container" class="loading">Loading orders...</div>
        </div>
    </div>

    <script>
        let cart = JSON.parse(localStorage.getItem('cart') || '[]');
        const userId = localStorage.getItem('userId') || 'user_' + Math.random().toString(36).substr(2, 9);
        localStorage.setItem('userId', userId);

        function updateCartCount() {
            const count = cart.reduce((sum, item) => sum + item.quantity, 0);
            document.getElementById('cart-count').textContent = count;
        }

        async function loadOrders() {
            try {
                const response = await fetch('/api/orders/user?user_id=' + userId);
                const orders = await response.json();
                
                const container = document.getElementById('orders-container');
                
                if (orders.length === 0) {
                    container.innerHTML = '<div class="empty-state"><h2>No orders yet</h2><p><a href="/">Start Shopping</a></p></div>';
                    return;
                }

                container.innerHTML = '';
                orders.forEach(order => {
                    const orderCard = document.createElement('div');
                    orderCard.className = 'order-card';
                    
                    const date = new Date(order.created_at);
                    let itemsHtml = '';
                    order.items.forEach(item => {
                        itemsHtml += 
                            '<div class="order-item">' +
                                '<span>' + item.name + ' x ' + item.quantity + '</span>' +
                                '<span>$' + (item.price * item.quantity).toFixed(2) + '</span>' +
                            '</div>';
                    });

                    orderCard.innerHTML = 
                        '<div class="order-header">' +
                            '<div class="order-id">Order #' + order.id + '</div>' +
                            '<div class="order-status status-' + order.status + '">' + order.status + '</div>' +
                        '</div>' +
                        '<div style="color: #666; margin-bottom: 15px;">' + date.toLocaleString() + '</div>' +
                        '<div style="margin-bottom: 15px;">' +
                            itemsHtml +
                        '</div>' +
                        '<div style="text-align: right; font-size: 1.2em; font-weight: bold; color: #667eea;">' +
                            'Total: $' + order.total.toFixed(2) +
                        '</div>';
                    container.appendChild(orderCard);
                });
            } catch (error) {
                document.getElementById('orders-container').innerHTML = 
                    '<div class="error">Failed to load orders. Please try again later.</div>';
            }
        }

        updateCartCount();
        loadOrders();
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

