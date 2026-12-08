import { AlertDialog, Button, Flex } from "@radix-ui/themes"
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
        <AlertDialog.Root
            open={props.open}
            onOpenChange={open => {
                if (!open && !loading) {
                    props.onCancel()
                }
            }}
        >
            <AlertDialog.Content maxWidth="450px">
                <AlertDialog.Title>{props.title}</AlertDialog.Title>
                <AlertDialog.Description size="2">
                    {props.body}
                </AlertDialog.Description>
                <Flex gap="3" mt="4" justify="end">
                    <AlertDialog.Cancel>
                        <Button variant="soft" color="gray" disabled={loading}>
                            Cancel
                        </Button>
                    </AlertDialog.Cancel>
                    {/* Plain Button (not AlertDialog.Action) so the dialog stays open while loading */}
                    <Button
                        color={props.okColor === 'error' ? 'red' : undefined}
                        loading={loading}
                        onClick={onOk}
                    >
                        {props.okText ?? 'OK'}
                    </Button>
                </Flex>
            </AlertDialog.Content>
        </AlertDialog.Root>
    )
}

export default ConfirmModal;
