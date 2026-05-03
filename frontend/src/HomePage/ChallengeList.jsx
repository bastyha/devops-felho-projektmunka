import { NavLink } from 'react-router';
import CenteredProgess from '../CenteredProgess';

function ChallengeList({ items }) {
  if (items == undefined) {
    return <CenteredProgess />;
  }

  if (items == null) {
    return <p className="centered">An error happened during fetch</p>;
  }

  if (items.length == 0) {
    return <p className="centered">Nothing of the sort</p>;
  }

  return (
    <div className="item-list">
      {items.map((item) => {
        return (
          <NavLink
            className="list-item"
            key={`${item.Challenge.Id}:${item.Diary.Id}`}
            to={`/challenges/${item.Challenge.Id}`}
          >
            {item.Challenge.Title}
          </NavLink>
        );
      })}
    </div>
  );
}

export default ChallengeList;
