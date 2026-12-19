import 'package:retrovibed/timex.dart' as timex;

// a part of a V that can be shown and edited, a number in a box or a button that flips.
abstract interface class Part<V> {
  // edit mode has a box for it.
  bool get numeric;
  // edit mode has a button that flips it, pressing it calls flip.
  bool get toggle;
  // the boxes a numeric part has, and the digits of each one.
  int get boxes;
  int get width;
  String format(V v);
  int value(V v, {int chunk = 0});
  // v with this part set, completes with a FormatException when it can't be there.
  Future<V> set(V v, int n, {int chunk = 0});
  Future<V> flip(V v);
}

// text between the parts, or a part.
class Piece<V> {
  final String literal;
  final Part<V>? part;

  const Piece.literal(this.literal) : part = null;
  const Piece.part(Part<V> this.part) : literal = '';
}

// how a V is written as pieces, shown and edited by the temporal typography.
abstract interface class Template<V> {
  String get source;
  List<Piece<V>> get pieces;
  // every part can be edited.
  bool get editable;
  // what to show in place of the pieces, null to show them. never and always have no parts.
  String? unbounded(V v);
  // the separator at pieces[i] is not written for v.
  bool hidden(int i, V v);
  // v as edit mode starts from it, and the edited v as it is reported.
  V edit(V v);
  V commit(V v);
  // the exact value, shown when hovering the display.
  String describe(V v);
}

// a token of a layout as a part of a DateTime.
class InstantPart implements Part<DateTime> {
  final timex.Token token;

  const InstantPart(this.token);

  @override
  bool get numeric => token.numeric;

  @override
  bool get toggle => token.unit == timex.Unit.meridiem;

  // a fraction has a box for the milliseconds and one for the microseconds.
  @override
  int get boxes => token.unit == timex.Unit.fraction && token.digits >= 6 ? 2 : 1;

  @override
  int get width => switch (token.unit) {
    timex.Unit.year => 4,
    timex.Unit.fraction => 3,
    _ => 2,
  };

  @override
  String format(DateTime v) => token.format(v);

  @override
  int value(DateTime v, {int chunk = 0}) => token.value(v, chunk: chunk);

  @override
  Future<DateTime> set(DateTime v, int n, {int chunk = 0}) => token.set(v, n, chunk: chunk);

  @override
  Future<DateTime> flip(DateTime v) => token.set(v, token.value(v) == 1 ? 0 : 1);

  @override
  bool operator ==(Object other) => other is InstantPart && other.token == token;

  @override
  int get hashCode => token.hashCode;
}

// a layout written for a DateTime, edited in local time and reported in UTC.
class Instant implements Template<DateTime> {
  final timex.Layout layout;

  const Instant(this.layout);

  @override
  String get source => layout.source;

  @override
  List<Piece<DateTime>> get pieces => [
    for (final s in layout.segments) s.token == null ? Piece.literal(s.literal) : Piece.part(InstantPart(s.token!)),
  ];

  @override
  bool get editable => layout.editable;

  @override
  String? unbounded(DateTime v) {
    if (timex.inf.difference(v).inMilliseconds == 0) return 'never';
    if (timex.neginf.difference(v).inMilliseconds == 0) return 'always';
    return null;
  }

  // a separator in front of a fraction that shows nothing is not written either.
  @override
  bool hidden(int i, DateTime v) {
    final segments = layout.segments;
    final next = i + 1 < segments.length ? segments[i + 1].token : null;
    return segments[i].token?.unit == timex.Unit.separator && next != null && next.format(v).isEmpty;
  }

  // never and always start from the epoch.
  @override
  DateTime edit(DateTime v) => unbounded(v) == null ? v.toLocal() : DateTime.fromMillisecondsSinceEpoch(0);

  @override
  DateTime commit(DateTime v) => v.toUtc();

  @override
  String describe(DateTime v) => v.toIso8601String();
}
