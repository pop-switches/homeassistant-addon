import React from "react"
import { Config } from "../../api";
import { Button, Dialog, Flex, Text, TextField } from "@radix-ui/themes";
import { z } from "zod";
import { useSnackbar } from "../snackbar";

const switchSchema = z.object({
  name: z.string()
    .min(1, "Switch name is required")
    .max(50, "Name must be 50 characters or less")
});

export type NewSwitchModalProps = {
  show?: boolean,
  onShow?: () => void,
  onHide?: () => void,
  onConfirm?: (remoteName: string) => Promise<Config>,
}

const NewSwitchModal: React.FC<NewSwitchModalProps> = (props) => {
  const snackbar = useSnackbar();
  const [name, setName] = React.useState("");
  const [error, setError] = React.useState<string | undefined>(undefined);
  const [submitting, setSubmitting] = React.useState(false);

  const onShow = props.onShow ?? (() => {});
  const onHide = props.onHide ?? (() => {});

  // Start from a clean form each time the dialog opens
  React.useEffect(() => {
    if (props.show) {
      setName("");
      setError(undefined);
      onShow();
    }
  }, [props.show]);

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault();

    const parsed = switchSchema.safeParse({ name });
    if (!parsed.success) {
      setError(parsed.error.issues[0]?.message ?? "Invalid name");
      return;
    }

    setError(undefined);
    setSubmitting(true);

    try {
      const onConfirm = props.onConfirm ?? (async (_: string) => {});
      await onConfirm(parsed.data.name);
      onHide();
    } catch (err) {
      snackbar.show(`Failed to add switch: ${String(err)}`, "error");
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Dialog.Root open={!!props.show} onOpenChange={open => { if (!open) onHide() }}>
      <Dialog.Content maxWidth="400px">
        <form onSubmit={handleSubmit} noValidate>
          <Dialog.Title>Add switch</Dialog.Title>
          <Flex direction="column" gap="1">
            <Text as="label" size="2" weight="medium" htmlFor="new-switch-name">Name</Text>
            <TextField.Root
              id="new-switch-name"
              autoFocus
              value={name}
              color={error ? "red" : undefined}
              aria-invalid={!!error}
              onChange={event => setName(event.target.value)}
            />
            {error && <Text size="1" color="red">{error}</Text>}
          </Flex>
          <Flex gap="3" mt="4" justify="end">
            <Dialog.Close>
              <Button type="button" variant="soft" color="gray">Cancel</Button>
            </Dialog.Close>
            <Button type="submit" loading={submitting}>Save</Button>
          </Flex>
        </form>
      </Dialog.Content>
    </Dialog.Root>
  );
};

export default NewSwitchModal;
