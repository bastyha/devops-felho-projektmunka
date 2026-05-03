import { NavLink } from 'react-router';

function ChallengeLine({ challenge }) {
  return (
    <NavLink to={`/challenges/${challenge.Id}`} className="search-line">
      {challenge.Title}
    </NavLink>
  );
}

export default ChallengeLine;
