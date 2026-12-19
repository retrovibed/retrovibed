// a value or a failure, switch over it to handle both.
sealed class Maybe<T> {
  const Maybe();

  // the value, or fallback for a failure.
  T or(T fallback) => switch (this) {
    Ok(:final value) => value,
    Failed() => fallback,
  };
}

final class Ok<T> extends Maybe<T> {
  final T value;

  const Ok(this.value);
}

final class Failed<T> extends Maybe<T> {
  // whatever the failure wants to carry, match on its type.
  final Object error;

  const Failed(this.error);
}
