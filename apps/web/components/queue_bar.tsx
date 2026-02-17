import { Progress } from "@quevent/ui/components/progress";

export const QueueBar = () => {
  return (
    <div className="queue-bar w-3xl">
      <Progress value={50} />
    </div>
  );
};
