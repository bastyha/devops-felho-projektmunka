import { Button } from '@mui/material';
import CloudUploadIcon from '@mui/icons-material/CloudUpload';
import { useRef, useState } from 'react';
import CloseIcon from '@mui/icons-material/Close';

function FileInput({
  fileRef,
  name,
  label,
  className,
  defaultImage,
  setDeleteCurrentImage,
}) {
  const [image, setImage] = useState(defaultImage);
  const backUpRef = useRef(null);

  return (
    <div className="fileinput-container">
      {!!image && (
        <div className="added-file">
          <div>{image.name}</div>
          <button
            className="icon"
            type="button"
            onClick={() => {
              setImage(null);
              if (setDeleteCurrentImage) {
                setDeleteCurrentImage(true);
              }
              if (fileRef?.current) {
                fileRef.current.value = '';
                return;
              }
              backUpRef.current.value = '';
            }}
          >
            <CloseIcon />
          </button>
        </div>
      )}
      <label
        htmlFor="fileinput"
        className={`fileinput ${image ? 'image-chosen' : ''} ${className ?? ''}`}
      >
        <div>
          <CloudUploadIcon />
        </div>
        <div>{label}</div>
        <input
          ref={fileRef || backUpRef}
          id="fileinput"
          name={name}
          type="file"
          accept="image/jpeg, image/png"
          onChange={(e) => {
            setImage(e.target.files[0]);
          }}
        />
      </label>
    </div>
  );
}

export default FileInput;
