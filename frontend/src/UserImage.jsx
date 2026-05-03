import defImage from './assets/profile.jpg';

function UserImage({ imageContent, className }) {
  if (!imageContent) {
    return (
      <img className={`user-image ${className}`} src={defImage} alt="default" />
    );
  }
  return (
    <img
      className={`user-image ${className}`}
      src={`data:image/jpeg;base64,${imageContent}`}
      alt="profile image"
    />
  );
}

export default UserImage;
