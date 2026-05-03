import CenteredProgess from '../CenteredProgess';
import Post from './Post';

function PostList({ posts, users, ownerId, className }) {
  if (!posts) {
    return <CenteredProgess />;
  }
  return (
    <div className={`post-list ${className}`}>
      {posts.map((post) => {
        return (
          <Post
            post={post}
            key={post.Id}
            user={users[post.UserId]}
            ownerId={ownerId}
          />
        );
      })}
    </div>
  );
}

export default PostList;
