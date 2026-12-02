import { useContext } from 'react';
import UserContext from './user-context';

export function useUserContext() {
  return useContext(UserContext);
}
