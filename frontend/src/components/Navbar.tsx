import { AppBar, Toolbar, Typography, Button, Box } from '@mui/material';
import { Link, useNavigate } from 'react-router-dom';
import { useDispatch, useSelector } from 'react-redux';
import { logout } from '../store/authSlice';
import type { RootState } from '../store/store';

const Navbar = () => {
    const dispatch = useDispatch();
    const navigate = useNavigate();
    const { isAuthenticated, token } = useSelector((state: RootState) => state.auth);

    // Decode token to check admin status (simple check, ideally backend verifies)
    let isAdmin = false;
    if (token) {
        try {
            const payload = JSON.parse(atob(token.split('.')[1]));
            isAdmin = payload.admin === true;
        } catch (e) {
            console.error("Invalid token");
        }
    }

    const handleLogout = () => {
        dispatch(logout());
        navigate('/login');
    };

    if (!isAuthenticated) return null;

    return (
        <AppBar position="static">
            <Toolbar>
                <Typography variant="h6" component="div" sx={{ flexGrow: 1 }}>
                    Food Order App
                </Typography>
                <Box>
                    <Button color="inherit" component={Link} to="/dashboard">Menu</Button>
                    <Button color="inherit" component={Link} to="/history">My Orders</Button>
                    {isAdmin && <Button color="inherit" component={Link} to="/admin">Admin</Button>}
                    <Button color="inherit" onClick={handleLogout} sx={{ ml: 2, bgcolor: 'error.main' }}>Logout</Button>
                </Box>
            </Toolbar>
        </AppBar>
    );
};

export default Navbar;
