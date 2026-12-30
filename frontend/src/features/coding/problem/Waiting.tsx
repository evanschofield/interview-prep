import { useEffect, useState } from "react";

import { LoadingState } from "../../../design/States";

/** Says what is running. When it takes longer than usual, it also says why. */
export function Waiting({
  label,
  slow,
  after = 5_000,
}: {
  label: string;
  slow: string;
  after?: number;
}) {
  const [late, setLate] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => {
      setLate(true);
    }, after);
    return () => {
      clearTimeout(timer);
    };
  }, [after]);
  return <LoadingState label={late ? `${label}. ${slow}` : label} />;
}
