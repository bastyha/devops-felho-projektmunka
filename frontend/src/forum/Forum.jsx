import { useEffect, useRef, useState } from 'react';
import {
  createForumPost,
  getForum,
  getPostsForForum,
  getUsersForForum,
} from '../rest/forum';
import { useNavigate, useParams } from 'react-router';
import PostInput from '../post/PostInput';
import PostList from '../post/PostList';
import Post from '../post/Post';
import ForumDetails from './ForumDetails';
import useWebsocket from '../useWebsocket';

function Forum() {
  const navigate = useNavigate();
  const { forumId } = useParams();

  const [forumDetails, setForumDetails] = useState();
  const [owner, setOwner] = useState();
  const [posts, setPosts] = useState();
  const [users, setUsers] = useState();
  const [solution, setSolution] = useState();

  useWebsocket(forumDetails?.Id, (event) => {
    (async () => {
      if (event.data == 'FORUM') {
        await getForumDetails(forumId);
      } else {
        await getPosts(forumId);
      }
    })();
  });

  async function getForumDetails(id) {
    try {
      const { ForumDetails, Owner } = await getForum(id);
      setForumDetails(ForumDetails);
      setOwner(Owner);
    } catch {
      console.error('Failed to get forum details');
      navigate('/notfound');
    }
  }
  async function getPosts(id) {
    try {
      const { Solution, Posts } = await getPostsForForum(id);
      const _users = await getUsersForForum(id);
      setPosts(Posts);
      setSolution(Solution);
      setUsers(_users);
    } catch {
      console.error('Failed to get posts');
    }
  }

  useEffect(() => {
    (async () => {
      getForumDetails(forumId);
      getPosts(forumId);
    })();
  }, [forumId]);

  const textRef = useRef();
  const fileRef = useRef();

  function handleSubmit(e) {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    formData.set('TextContent', formData.get('TextContent').trim());
    if (
      formData.get('TextContent').length <= 0 &&
      formData.get('ImageContent').name.length <= 0
    ) {
      textRef.current.focus();
      return;
    }
    textRef.current.value = '';
    fileRef.current.value = '';
    createForumPost(forumDetails.Id, formData);
  }

  if (!forumDetails || !owner || !posts || !users) {
    return null;
  }

  return (
    <div className="forum">
      <div className="forum-scrollable">
        <ForumDetails
          forumDetails={forumDetails}
          owner={owner}
          solution={solution}
          users={users}
        />
        <PostList
          posts={posts}
          users={users}
          ownerId={owner.Id}
          className="forum-posts"
        />
      </div>
      <form onSubmit={handleSubmit}>
        <PostInput
          className="forum-input"
          textRef={textRef}
          fileRef={fileRef}
        />
      </form>
    </div>
  );
}

export default Forum;
