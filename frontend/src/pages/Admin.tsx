import { useEffect, useState } from 'react';
import { Container, Typography, Paper, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, Chip } from '@mui/material';
import api from '../utils/api';

interface Order {
    order_id: string;
    user_id: number;
    items: { name: string; price: number }[];
    total: number;
    status: string;
}

const Admin = () => {
    const [orders, setOrders] = useState<Order[]>([]);

    useEffect(() => {
        const fetchOrders = async () => {
            try {
                const res = await api.get('/admin/orders');
                setOrders(res.data);
            } catch (err) {
                console.error("Failed to fetch admin orders");
            }
        };
        fetchOrders();

        // Connect to Admin WebSocket
        const ws = new WebSocket('ws://localhost:8080/ws/order/admin');
        ws.onmessage = (event) => {
            const update = JSON.parse(event.data);
            console.log("Admin WS Update:", update);

            setOrders(prevOrders => {
                // Check if order exists
                const exists = prevOrders.find(o => o.order_id === update.order_id);

                if (exists) {
                    // Update Status
                    return prevOrders.map(o =>
                        o.order_id === update.order_id ? { ...o, status: update.status } : o
                    );
                } else if (update.status === 'PENDING') {
                    // New Order (Add to top)
                    // Ensure the update object has all Order fields (backend sends full JSON for PENDING)
                    return [update, ...prevOrders];
                }
                return prevOrders;
            });
        };

        return () => ws.close();
    }, []);

    return (
        <Container maxWidth="lg" sx={{ mt: 4 }}>
            <Typography variant="h4" gutterBottom>Admin Dashboard</Typography>
            <TableContainer component={Paper}>
                <Table>
                    <TableHead>
                        <TableRow sx={{ bgcolor: '#eee' }}>
                            <TableCell>Order ID</TableCell>
                            <TableCell>User ID</TableCell>
                            <TableCell>Items</TableCell>
                            <TableCell>Total</TableCell>
                            <TableCell>Status</TableCell>
                        </TableRow>
                    </TableHead>
                    <TableBody>
                        {orders.map((order) => (
                            <TableRow key={order.order_id}>
                                <TableCell>{order.order_id.slice(0, 8)}</TableCell>
                                <TableCell>{order.user_id}</TableCell>
                                <TableCell>{order.items.map(i => i.name).join(", ")}</TableCell>
                                <TableCell>${order.total.toFixed(2)}</TableCell>
                                <TableCell>
                                    <Chip
                                        label={order.status}
                                        color={order.status === 'DELIVERED' ? 'success' : order.status === 'PENDING' ? 'warning' : 'primary'}
                                        size="small"
                                    />
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </TableContainer>
        </Container>
    );
};

export default Admin;
