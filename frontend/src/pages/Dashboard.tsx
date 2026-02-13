import { useState, useEffect } from 'react';
import { useSelector, useDispatch } from 'react-redux';
import { useNavigate } from 'react-router-dom';
import { Container, Typography, Card, CardContent, CardActions, Button, List, ListItem, ListItemText, Paper, Chip, Box } from '@mui/material';
import type { RootState } from '../store/store';
import { logout } from '../store/authSlice';
import api from '../utils/api';

const MENU_ITEMS = [
    { id: 1, name: 'Burger', price: 5.99 },
    { id: 2, name: 'Pizza', price: 8.99 },
    { id: 3, name: 'Sushi', price: 12.99 },
];

const Dashboard = () => {
    const { isAuthenticated } = useSelector((state: RootState) => state.auth);
    const dispatch = useDispatch();
    const navigate = useNavigate();
    const [cart, setCart] = useState<any[]>([]);
    const [activeOrder, setActiveOrder] = useState<any>(null);
    const [orderStatus, setOrderStatus] = useState<string>('');

    useEffect(() => {
        if (!isAuthenticated) {
            navigate('/login');
        }
    }, [isAuthenticated, navigate]);

    useEffect(() => {
        if (activeOrder) {
            // Connect to WebSocket
            const ws = new WebSocket(`ws://localhost:8080/ws/order/${activeOrder.order_id}`);

            ws.onmessage = (event) => {
                const data = JSON.parse(event.data);
                console.log("WS Update:", data);
                setOrderStatus(data.status);
            };

            ws.onopen = () => console.log("WS Connected");
            ws.onerror = (err) => console.error("WS Error:", err);

            return () => ws.close();
        }
    }, [activeOrder]);

    const addToCart = (item: any) => {
        setCart([...cart, { ...item, quantity: 1 }]);
    };

    const placeOrder = async () => {
        try {
            const payload = {
                items: cart,
                total: cart.reduce((acc, item) => acc + item.price, 0),
            };
            const res = await api.post('/order', payload);
            setActiveOrder(res.data);
            setOrderStatus('PENDING');
            setCart([]);
            alert(`Order Placed! ID: ${res.data.order_id}`);
        } catch (error) {
            alert('Failed to place order');
        }
    };

    const handleLogout = () => {
        dispatch(logout());
        navigate('/login');
    };

    return (
        <Container maxWidth="md" sx={{ mt: 4 }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 3 }}>
                <Typography variant="h4">Food Menu</Typography>
                <Button variant="outlined" color="secondary" onClick={handleLogout}>Logout</Button>
            </Box>

            {/* Track Order */}
            {activeOrder && (
                <Paper elevation={3} sx={{ p: 2, mb: 4, bgcolor: '#e3f2fd' }}>
                    <Typography variant="h6">Track Order #{activeOrder.order_id.slice(0, 8)}</Typography>
                    <Box sx={{ mt: 2 }}>
                        <Chip
                            label={orderStatus}
                            color={orderStatus === 'DELIVERED' ? 'success' : orderStatus === 'PENDING' ? 'warning' : 'primary'}
                            sx={{ fontSize: '1.2rem', p: 2 }}
                        />
                    </Box>
                </Paper>
            )}

            <Box sx={{ display: 'flex', gap: 3, flexDirection: { xs: 'column', md: 'row' } }}>
                <Box sx={{ flex: 2 }}>
                    <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 2 }}>
                        {MENU_ITEMS.map((item) => (
                            <Card key={item.id} sx={{ width: { xs: '100%', sm: '48%' } }}>
                                <CardContent>
                                    <Typography variant="h5">{item.name}</Typography>
                                    <Typography color="text.secondary">${item.price}</Typography>
                                </CardContent>
                                <CardActions>
                                    <Button size="small" onClick={() => addToCart(item)}>Add to Cart</Button>
                                </CardActions>
                            </Card>
                        ))}
                    </Box>
                </Box>

                <Box sx={{ flex: 1 }}>
                    <Paper elevation={2} sx={{ p: 2 }}>
                        <Typography variant="h6">Cart</Typography>
                        <List>
                            {cart.map((item, index) => (
                                <ListItem key={index}>
                                    <ListItemText primary={item.name} secondary={`$${item.price}`} />
                                </ListItem>
                            ))}
                        </List>
                        {cart.length > 0 && (
                            <Button fullWidth variant="contained" color="primary" onClick={placeOrder}>
                                Place Order
                            </Button>
                        )}
                    </Paper>
                </Box>
            </Box>
        </Container>
    );
};

export default Dashboard;
