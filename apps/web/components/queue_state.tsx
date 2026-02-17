import { Spinner } from "@quevent/ui/components/spinner";

export const QueueState = () => {
  return (
    <div className="flex items-center gap-4">
      <Spinner className="size-8" />
      <p className="text-lg">
        <span className="text-xl font-bold">10</span> Queue ahead of you!
      </p>
    </div>
  );
};
