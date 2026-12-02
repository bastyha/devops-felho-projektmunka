import { Outlet } from 'react-router';
import Header from './Header';
import { useUserContext } from '../context/useUserContext';

function Layout() {
  const { user } = useUserContext();
  return (
    <div className="layout">
      {user && <Header />}
      <Outlet />
    </div>
  );
}

export default Layout;
