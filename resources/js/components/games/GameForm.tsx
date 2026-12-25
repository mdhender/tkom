import { Form } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Description, ErrorMessage, Field, FieldGroup, Fieldset, Label } from '@/components/catalyst/fieldset';
import { Input } from '@/components/catalyst/input';
import { Textarea } from '@/components/catalyst/textarea';
import type { Game } from '@/types';

type Props = {
    game?: Game;
    submitLabel: string;
    cancelHref: string;
};

export function GameForm({ game, submitLabel, cancelHref }: Props) {
    return (
        <Form action={game ? `/games/${game.id}` : '/games'} method={game ? 'patch' : 'post'} className="max-w-xl">
            {({ errors, processing }) => (
                <>
                    <Fieldset>
                        <FieldGroup>
                            <Field>
                                <Label>Name</Label>
                                <Input
                                    name="name"
                                    required
                                    autoComplete="off"
                                    data-1p-ignore="true"
                                    data-lpignore="true"
                                    data-bwignore="true"
                                    data-form-type="other"
                                    data-protonpass-ignore="true"
                                    defaultValue={game?.name}
                                    invalid={!!errors.name}
                                />
                                {errors.name && <ErrorMessage>{errors.name}</ErrorMessage>}
                            </Field>
                            <Field>
                                <Label>Description</Label>
                                <Description>Optional. Shown to everyone in the game.</Description>
                                <Textarea
                                    name="description"
                                    rows={4}
                                    defaultValue={game?.description ?? ''}
                                    invalid={!!errors.description}
                                />
                                {errors.description && <ErrorMessage>{errors.description}</ErrorMessage>}
                            </Field>
                        </FieldGroup>
                    </Fieldset>
                    <div className="mt-8 flex gap-3">
                        <Button type="submit" disabled={processing}>
                            {submitLabel}
                        </Button>
                        <Button plain href={cancelHref}>
                            Cancel
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}
