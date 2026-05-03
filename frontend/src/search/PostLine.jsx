import { NavLink } from 'react-router';

function PostLine({ post }) {
  return (
    <NavLink
      to={
        post.Post.ForumId
          ? `/forums/${post.Post.ForumId}`
          : `/diaries/${post.Post.DiaryId}`
      }
      className="search-line"
    >
      <div>{post.Post.TextContent}</div>
      {!!post.Post.ImageContent && (
        <img
          className="post-image"
          src={`data:image/jpeg;base64,${post.Post.ImageContent}`}
          alt="post image"
        />
      )}
    </NavLink>
  );
}

export default PostLine;
