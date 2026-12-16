import Button from "@mui/material/Button"
import Dialog from "@mui/material/Dialog"
import DialogActions from "@mui/material/DialogActions"
import DialogContent from "@mui/material/DialogContent"
import DialogContentText from "@mui/material/DialogContentText"
import DialogTitle from "@mui/material/DialogTitle"
import React from "react"

export type ConfirmProps = {
    body: React.ReactNode,
    title: string,
    open: boolean,
    onOk: () => Promise<void>,
    onCancel: () => void,
    okText?: string,
    okColor?: 'primary' | 'error',
}

const ConfirmModal: React.FC<ConfirmProps> = props => {
    const [loading, setLoading] = React.useState(false)

    React.useEffect(() => {
        if (!props.open) {
            setLoading(false)
        }
    }, [props.open])

    const onOk = async () => {
        setLoading(true)

        try {
            await props.onOk()
        } catch(e) {
            console.error(e)
        } finally {
            setLoading(false)
        }
    }

    return (
        <Dialog
            open={props.open}
            maxWidth="xs"
            fullWidth
            role="alertdialog"
            onClose={() => { if (!loading) props.onCancel() }}
        >
            <DialogTitle>{props.title}</DialogTitle>
            <DialogContent>
                <DialogContentText>{props.body}</DialogContentText>
            </DialogContent>
            <DialogActions>
                <Button color="inherit" disabled={loading} onClick={props.onCancel}>
                    Cancel
                </Button>
                <Button
                    variant="contained"
                    color={props.okColor === 'error' ? 'error' : 'primary'}
                    loading={loading}
                    onClick={onOk}
                >
                    {props.okText ?? 'OK'}
                </Button>
            </DialogActions>
        </Dialog>
    )
}

export default ConfirmModal;
