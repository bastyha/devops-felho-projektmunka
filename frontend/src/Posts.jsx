import { useUserContext } from "./context/UserContext";

function Posts(){
  const {user} = useUserContext();
  return <div>
    Test for now
  Hello {user?.Name}
    </div>;
}

export default Posts;
