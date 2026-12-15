import {toast} from 'sonner';

import {UpdateToastContent} from './UpdateToast';

const UPDATE_TOAST_ID = 'app-update';

export function showUpdateToast(nextVersion: string | null, onConfirm: () => Promise<void>) {
  toast.custom((id) => <UpdateToastContent toastId={id} nextVersion={nextVersion} onConfirm={onConfirm} />, {
    id: UPDATE_TOAST_ID,
    duration: Infinity
  });
}
