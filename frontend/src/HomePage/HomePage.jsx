import { useEffect, useState } from 'react';
import ItemList from './ItemList';
import ProfileDisplay from '../ProfileDisplay';
import { useNavigate, useParams } from 'react-router';
import {
  getContributedChallenges,
  getContributedForums,
  getDiaries,
  getOwnedForums,
  getUser,
} from '../rest/user';
import { useUserContext } from '../context/useUserContext';

import ListContainer from './ListContainer';
import ChallengeList from './ChallengeList';
import CenteredProgess from '../CenteredProgess';

const LIMIT = 3;

function HomePage() {
  const navigate = useNavigate();

  const { userId } = useParams();
  const [user, setUser] = useState();
  const { user: currentUser } = useUserContext();

  const [diaries, setDiaries] = useState();
  const [ownedForums, setOwnedForums] = useState();
  const [contributedForums, setContributedForums] = useState();
  const [challenges, setChallenges] = useState();

  useEffect(() => {
    (async () => {
      try {
        if (!userId) {
          setUser(currentUser);
          return;
        }
        const _user = await getUser(userId);
        setUser(_user);
      } catch {
        console.error("Couldn't fetch user");
        navigate('/notfound');
      }
    })();
  }, [userId, currentUser]);

  useEffect(() => {
    if (!user) {
      return;
    }
    (async () => {
      try {
        const _diaries = await getDiaries(user.Id, LIMIT);
        setDiaries(_diaries);
      } catch {
        setDiaries(null);
        console.error('Failed to fetch diaries');
      }
      try {
        const _ownedForums = await getOwnedForums(user.Id, LIMIT);
        setOwnedForums(_ownedForums);
      } catch {
        setOwnedForums(null);
        console.error('Failed to fetch owned forums');
      }
      try {
        const _contributedForums = await getContributedForums(user.Id, LIMIT);
        setContributedForums(_contributedForums);
      } catch {
        setContributedForums(null);
        console.error('Failed to fetch contributed forums');
      }
      try {
        const _challenges = await getContributedChallenges(user.Id, LIMIT);
        setChallenges(_challenges);
      } catch {
        setChallenges(null);
        console.error('Failed to fetch challenges');
      }
    })();
  }, [user]);

  if (!user) {
    return <CenteredProgess />;
  }
  return (
    <div className="home-page">
      <div>
        <ProfileDisplay user={user} />
      </div>
      <div className="recents">
        <ListContainer
          title="Recent diaries"
          onClick={user == currentUser && (() => navigate('/diaries/new'))}
          onMore={
            !!diaries?.length && (() => navigate(`/users/${user.Id}/diaries`))
          }
        >
          <ItemList items={diaries} navRoot="/diaries" />
        </ListContainer>
        <ListContainer
          title="Recent discussions in your forums"
          onClick={user == currentUser && (() => navigate('/forums/new'))}
          onMore={
            !!ownedForums?.length &&
            (() => navigate(`/users/${user.Id}/forums/created`))
          }
        >
          <ItemList items={ownedForums} navRoot="/forums" />
        </ListContainer>
        <ListContainer
          title="Forums you recently contributed to"
          onClick={user == currentUser && (() => navigate('/forums/new'))}
          onMore={
            !!contributedForums?.length &&
            (() => navigate(`/users/${user.Id}/forums/contributed`))
          }
        >
          <ItemList items={contributedForums} navRoot="/forums" />
        </ListContainer>
        <ListContainer
          title="Challenges you were a part of"
          onMore={
            !!challenges?.length &&
            (() => navigate(`/users/${user.Id}/challenges`))
          }
          onClick={currentUser?.Admin && (() => navigate('/challenges/new'))}
        >
          <ChallengeList items={challenges} />
        </ListContainer>
      </div>
    </div>
  );
}

export default HomePage;
