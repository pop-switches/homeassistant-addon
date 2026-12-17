import Button from "@mui/material/Button"
import DialogContentText from "@mui/material/DialogContentText"
import React from "react"

import HaDialog from "./ha-dialog"

export type ConfirmProps = {
    body: React.ReactNode,
    title: string,
    supertitle?: string,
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
        <HaDialog
            open={props.open}
            role="alertdialog"
            title={props.title}
            supertitle={props.supertitle}
            busy={loading}
            onClose={props.onCancel}
            actions={<>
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
            </>}
        >
            <DialogContentText>{props.body}</DialogContentText>
        </HaDialog>
    )
}

export default ConfirmModal;
