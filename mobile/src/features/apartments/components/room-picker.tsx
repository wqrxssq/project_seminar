import type { Room } from '@/api/generated/models';
import { ChoiceButton } from '@/features/apartments/components/choice-button';

type RoomPickerProps = {
  rooms: Room[];
  value: string | null;
  onChange: (roomId: string | null) => void;
  noneLabel: string;
  roomLabel: (name: string) => string;
};

export function RoomPicker({ rooms, value, onChange, noneLabel, roomLabel }: RoomPickerProps) {
  return (
    <>
      <ChoiceButton label={noneLabel} selected={value === null} onPress={() => onChange(null)} />
      {rooms.map((room) => (
        <ChoiceButton
          key={room.id}
          label={roomLabel(room.name)}
          selected={value === room.id}
          onPress={() => onChange(room.id)}
        />
      ))}
    </>
  );
}
