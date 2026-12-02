import { useUserContext } from "./context/useUserContext";

function Posts(){
  const {user} = useUserContext();
  return <div>
    Test for now
  Hello {user?.Name}
    </div>;
}

export default Posts;
