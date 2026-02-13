import { useEffect, useState } from 'react';
import { Container, Typography, Paper, List, ListItem, ListItemText, Chip, Box, Divider } from '@mui/material';
import api from '../utils/api';

interface Order {
    order_id: string;
    items: { name: string; price: number }[];
    total: number;
    status: string;
    timeline: { status: string; time: string }[];
}

const History = () => {
    const [orders, setOrders] = useState<Order[]>([]);

    useEffect(() => {
        const fetchOrders = async () => {
            try {
                const res = await api.get('/orders');
                setOrders(res.data);
            } catch (err) {
                console.error("Failed to fetch orders");
            }
        };
        fetchOrders();
    }, []);

    return (
        <Container maxWidth="md" sx={{ mt: 4 }}>
            <Typography variant="h4" gutterBottom>Order History</Typography>
            {orders.length === 0 ? (
                <Typography>No past orders found.</Typography>
            ) : (
                <Paper elevation={2}>
                    <List>
                        {orders.map((order, index) => (
                            <Box key={order.order_id}>
                                <ListItem alignItems="flex-start">
                                    <ListItemText
                                        primary={
                                            <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                                                <Typography variant="h6">Order #{order.order_id.slice(0, 8)}</Typography>
                                                <Chip
                                                    label={order.status}
                                                    color={order.status === 'DELIVERED' ? 'success' : 'primary'}
                                                    size="small"
                                                />
                                            </Box>
                                        }
                                        secondary={
                                            <>
                                                <Typography component="span" variant="body2" color="text.primary">
                                                    Items: {order.items.map(i => i.name).join(", ")}
                                                </Typography>
                                                <br />
                                                <Typography component="span" variant="body2" fontWeight="bold">
                                                    Total: ${order.total.toFixed(2)}
                                                </Typography>
                                            </>
                                        }
                                    />
                                </ListItem>
                                {index < orders.length - 1 && <Divider component="li" />}
                            </Box>
                        ))}
                    </List>
                </Paper>
            )}
        </Container>
    );
};

export default History;
