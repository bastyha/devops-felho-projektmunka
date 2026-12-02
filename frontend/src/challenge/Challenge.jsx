import { useEffect, useState } from 'react';
import { NavLink, useNavigate, useParams } from 'react-router';
import {
  challengeWithDiary,
  clearChallenge,
  getChallenge,
  getChallengers,
  getCompatibleDiaries,
  saveScores,
} from '../rest/challenge';
import { useUserContext } from '../context/useUserContext';
import { Button, IconButton, NativeSelect, TextField } from '@mui/material';
import ChallengeDetails from './ChallengeDetails';
import DeleteIcon from '@mui/icons-material/Delete';
import UserImage from '../UserImage';
import useWebsocket from '../useWebsocket';
import CenteredProgess from '../CenteredProgess';

function isLetters(str) {
  return /^[A-Za-z]*$/.test(str);
}

function Challenge() {
  const navigate = useNavigate();
  const { challengeId } = useParams();
  const { user } = useUserContext();
  const [challenge, setChallenge] = useState();
  const [challengers, setChallengers] = useState();
  const [scores, setScores] = useState({});
  const [diaryOptions, setDiaryOptions] = useState([]);
  const [candidate, setCandidate] = useState();

  async function getScores() {
    try {
      const _challengers = await getChallengers(challenge.Id);
      setChallengers(_challengers);
    } catch (err) {
      console.error("Couldn't fetch challengers", err);
    }
  }

  async function getChallengeDetails() {
    try {
      const _challenge = await getChallenge(challengeId);
      setChallenge(_challenge);
    } catch {
      console.error("Couldn't fetch challenge");
      navigate('/notfound');
    }
  }

  async function getSubmittables() {
    if (!challenge?.Id) {
      return;
    }
    try {
      const _diaries = await getCompatibleDiaries(challenge.Id);
      setDiaryOptions(_diaries);
    } catch {
      console.error("Couldn't fetch diaries");
    }
  }

  useWebsocket(challenge?.Id, (event) => {
    (async () => {
      if (event.data == 'SCORES') {
        await getScores();
        await getSubmittables();
      } else {
        await getChallengeDetails();
      }
    })();
  });

  useEffect(() => {
    (async () => {
      await getChallengeDetails();
    })();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    if (!challenge?.Id) {
      return;
    }
    (async () => {
      await getScores();
    })();
    (async () => {
      await getSubmittables();
    })();
  }, [challenge?.Id]);

  useEffect(() => {
    if (!challengers) {
      return;
    }
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setScores(
      challengers.reduce((acc, curr) => {
        return {
          ...acc,
          [curr.Diary.Id]: {
            DiaryId: curr.Diary.Id,
            Score: curr.Score == null ? null : +curr.Score,
          },
        };
      }, {})
    );
  }, [challengers]);

  function onSave() {
    (async () => {
      saveScores(challenge.Id, Object.values(scores));
    })();
  }

  function submitDiary() {
    (async () => {
      await challengeWithDiary(challenge.Id, candidate);
    })();
  }
  if (!challenge) {
    return <CenteredProgess />;
  }

  const completed = new Date(challenge.DueDate) < new Date();
  return (
    <div className="challenge-container">
      <ChallengeDetails challenge={challenge} />
      <div className="submitter">
        <div>
          The challenge deadline:{' '}
          <b>
            {Intl.DateTimeFormat('hu-HU', {
              dateStyle: 'short',
              timeStyle: 'short',
            }).format(new Date(challenge.DueDate))}
          </b>
        </div>
        <select disabled={completed} onChange={() => {}}>
          <option value="unset" onClick={() => setCandidate()}>
            -- None chosen --
          </option>
          {diaryOptions.map((item) => (
            <option
              key={item.Id}
              value={item.Id}
              onClick={() => setCandidate(item.Id)}
            >
              {item.Name}
            </option>
          ))}
        </select>
        <button
          onClick={() => submitDiary()}
          disabled={!candidate || completed}
        >
          Submit
        </button>
      </div>
      {challengers && (
        <div className="leaderboard">
          <h1>LeaderBoard</h1>
          <div className="challenger head">
            <div>User</div>
            <div>Sumbission date</div>
            <div>Diary</div>
            <div className="score">Score</div>
            <div></div>
          </div>
          {challengers.map((item) => (
            <div className="challenger" key={item.Diary.Id}>
              <div className="user-details">
                <NavLink to={`/users/${item.User.Id}`}>
                  <UserImage imageContent={item.User.Image} />
                  <div className="ellipsis">{item.User.Name}</div>
                  <div className="ellipsis">{item.User.Email}</div>
                </NavLink>
              </div>
              <div className="postdate">
                {new Date(item.ChallengeDate).getFullYear() <
                new Date().getFullYear()
                  ? Intl.DateTimeFormat('hu-HU', {
                      year: 'numeric',
                      month: '2-digit',
                      day: '2-digit',
                      hour: '2-digit',
                      minute: '2-digit',
                    }).format(new Date(item.ChallengeDate))
                  : Intl.DateTimeFormat('hu-HU', {
                      month: '2-digit',
                      day: '2-digit',
                      hour: '2-digit',
                      minute: '2-digit',
                    }).format(new Date(item.ChallengeDate))}
              </div>

              <div>
                <NavLink to={`/diaries/${item.Diary.Id}`}>
                  {item.Diary.Name}
                </NavLink>
              </div>

              <div className="score">
                {!user.Admin ? (
                  (scores[item.Diary.Id]?.Score ?? 'Not scored yet')
                ) : (
                  <>
                    {item.Score == null && 'Not scored yet'}
                    <TextField
                      type="number"
                      value={scores[item.Diary.Id]?.Score ?? 0}
                      onChange={(e) => {
                        if (isLetters(e.target.value)) {
                          return;
                        }
                        setScores((prevState) => ({
                          ...prevState,
                          [item.Diary.Id]: {
                            ...prevState[item.Diary.Id],
                            Score: +e.target.value,
                          },
                        }));
                      }}
                    />
                  </>
                )}
              </div>
              {!completed && item.Diary.UserId == user.Id && (
                <button
                  className="icon"
                  onClick={() => clearChallenge(challenge.Id, item.Diary.Id)}
                >
                  <DeleteIcon />
                </button>
              )}
            </div>
          ))}
          {user.Admin && (
            <button onClick={onSave} className="save-scores">
              Save scores
            </button>
          )}
        </div>
      )}
    </div>
  );
}
export default Challenge;
