import { NavLink } from 'react-router';

function ForumLine({ forum }) {
  return (
    <NavLink to={`/forums/${forum.ForumDetails.Id}`} className="search-line">
      {forum.ForumDetails.Name}
    </NavLink>
  );
}

export default ForumLine;
