import React from "react";
import type { ErrorInfo, ReactNode } from "react";

interface ErrorBoundaryProps {
  children: ReactNode;
}

interface ErrorBoundaryState {
  error: Error | null;
}

class ErrorBoundary extends React.Component<ErrorBoundaryProps, ErrorBoundaryState> {
  state: ErrorBoundaryState = { error: null };

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error("Caught error in ErrorBoundary:", error, info);
  }

  render() {
    const { error } = this.state;
    if (!error) return this.props.children;
    return (
      <div className="flex min-h-screen items-center justify-center bg-[var(--km-canvas)] p-6 text-[var(--foreground)]">
        <section className="km-panel w-full max-w-lg p-6">
          <h2 className="text-lg font-semibold">Something went wrong</h2>
          <p className="mt-2 text-sm text-[var(--km-muted)]">
            {error.message || "An unexpected error occurred."} Reloading usually fixes this after an update.
          </p>
          <details className="mt-4 text-sm">
            <summary className="cursor-pointer text-[var(--km-muted)]">Error details</summary>
            <pre className="mt-2 max-h-64 overflow-auto rounded border border-[var(--km-border)] bg-[var(--km-panel-raised)] p-3 text-xs">
              {error.stack || "No stack trace available."}
            </pre>
          </details>
          <div className="mt-5 flex gap-3">
            <button
              type="button"
              onClick={() => window.location.reload()}
              className="rounded bg-[var(--primary)] px-4 py-2 text-sm font-medium text-[var(--primary-foreground)] hover:opacity-90"
            >
              Reload
            </button>
            <button
              type="button"
              onClick={() => window.location.assign("/")}
              className="rounded border border-[var(--km-border)] px-4 py-2 text-sm hover:bg-[var(--km-panel-raised)]"
            >
              Home
            </button>
          </div>
        </section>
      </div>
    );
  }
}

export default ErrorBoundary;
