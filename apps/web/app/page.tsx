import { QueueBar } from "@/components/queue_bar";
import { QueueState } from "@/components/queue_state";
import { Button } from "@quevent/ui/components/button";

export default function Page() {
  return (
    <div className="flex items-center justify-center min-h-svh">
      <div className="flex flex-col items-center justify-center gap-4">
        <QueueState />
        <QueueBar />
        <div className="flex flex-col gap-4">
          <Button variant="outline">Outline</Button>
        </div>
      </div>
    </div>
  );
}
