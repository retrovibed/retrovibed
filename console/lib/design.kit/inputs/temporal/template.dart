import 'dart:core' hide Duration;
import 'dart:core' as core show Duration;

import 'package:retrovibed/timex.dart' as timex;

// a part of a V that can be shown and edited, a number in a box or a button that flips.
abstract interface class Part<V> {
  // edit mode has a box for it.
  bool get numeric;
  // edit mode has a button that flips it, pressing it calls flip.
  bool get toggle;
  // the boxes a numeric part has, and the digits each one is wide for v.
  int get boxes;
  int width(V v);
  // the most digits a box accepts, a part that is not capped takes more than it shows.
  int limit(V v);
  // the digits a box shows at least, zero padded, a part wider than that has room to grow.
  int get pad;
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

  int get _width => switch (token.unit) {
    timex.Unit.year => 4,
    timex.Unit.fraction => 3,
    _ => 2,
  };

  @override
  int width(DateTime v) => _width;

  @override
  int limit(DateTime v) => _width;

  @override
  int get pad => _width;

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

// a token of a layout as a part of a Duration. the duration is the total, so a part holds what is left
// of it after the next larger part the layout has, and the largest one holds all of it. setting a part
// to more than it holds carries into the larger ones.
class SpanPart implements Part<core.Duration> {
  final timex.Token token;
  // the microseconds in the next larger part the layout has, for the first box and the second one.
  // null when there is none, that part is not capped.
  final (int?, int?) above;

  const SpanPart(this.token, this.above);

  // the microseconds one is worth, a fraction has a box for the milliseconds and one for the microseconds.
  static int _size(timex.Unit unit, int chunk) => switch (unit) {
    timex.Unit.day => 86400000000,
    timex.Unit.hour => 3600000000,
    timex.Unit.minute => 60000000,
    timex.Unit.second => 1000000,
    timex.Unit.fraction => chunk == 0 ? 1000 : 1,
    _ => 1,
  };

  int _unit(int chunk) => _size(token.unit, chunk);

  @override
  bool get numeric => switch (token.unit) {
    timex.Unit.day || timex.Unit.hour || timex.Unit.minute || timex.Unit.second || timex.Unit.fraction => true,
    _ => false,
  };

  @override
  bool get toggle => token.unit == timex.Unit.sign;

  @override
  int get boxes => token.unit == timex.Unit.fraction && token.digits >= 6 ? 2 : 1;

  // the largest part is as wide as the total needs.
  @override
  int width(core.Duration v) {
    if (token.unit == timex.Unit.fraction) return 3;
    if (above.$1 != null) return 2;
    final digits = value(v).toString().length;
    return digits < 2 ? 2 : digits;
  }

  // the largest part is not capped, the box grows as digits are typed.
  @override
  int limit(core.Duration v) => token.unit != timex.Unit.fraction && above.$1 == null ? 9 : width(v);

  @override
  int get pad => token.unit == timex.Unit.fraction ? 3 : 2;

  @override
  String format(core.Duration v) {
    switch (token.unit) {
      case timex.Unit.sign:
        return v.isNegative ? '-' : '+';
      case timex.Unit.fraction:
        final micros = (v.abs().inMicroseconds % 1000000).toString().padLeft(6, '0').padRight(token.digits, '0');
        final s = micros.substring(0, token.digits);
        return token.trim ? s.replaceFirst(RegExp(r'0+$'), '') : s;
      case timex.Unit.day || timex.Unit.hour || timex.Unit.minute || timex.Unit.second:
        final s = value(v).toString();
        if (token.padded) return s.padLeft(2, '0');
        return token.text.startsWith('_') ? s.padLeft(2, ' ') : s;
      default:
        return token.text;
    }
  }

  @override
  int value(core.Duration v, {int chunk = 0}) {
    if (!numeric) return 0;
    final n = v.abs().inMicroseconds ~/ _unit(chunk);
    final up = chunk == 0 ? above.$1 : above.$2;
    return up == null ? n : n % (up ~/ _unit(chunk));
  }

  // more than the part holds is not an error, the total grows and the larger parts show it.
  @override
  Future<core.Duration> set(core.Duration v, int n, {int chunk = 0}) async {
    if (!numeric) throw FormatException('${token.unit.name} cannot be set');
    final total = core.Duration(microseconds: v.abs().inMicroseconds + (n - value(v, chunk: chunk)) * _unit(chunk));
    return v.isNegative ? -total : total;
  }

  // a zero duration has no sign to flip.
  @override
  Future<core.Duration> flip(core.Duration v) async => -v;

  @override
  bool operator ==(Object other) =>
      other is SpanPart && other.token.unit == token.unit && other.token.text == token.text && other.above == above;

  @override
  int get hashCode => Object.hash(token.unit, token.text, above);
}

// a layout written for a Duration, the tokens are 02 days, 15 hours, 04 minutes, 05 seconds, .000 fractions
// of a second and ± the sign. the sign is kept when it is not in the layout.
class Span implements Template<core.Duration> {
  final timex.Layout layout;
  @override
  final List<Piece<core.Duration>> pieces;

  Span(this.layout) : pieces = _pieces(layout);

  static List<Piece<core.Duration>> _pieces(timex.Layout layout) {
    // what each part is worth in microseconds, to find the next larger one for each.
    final sizes = <int>{};
    for (final t in layout.segments.map((s) => s.token).nonNulls) {
      final boxes = SpanPart(t, (null, null)).boxes;
      for (var c = 0; c < boxes; c++) {
        if (SpanPart(t, (null, null)).numeric) sizes.add(SpanPart._size(t.unit, c));
      }
    }

    int? larger(int size) {
      final l = sizes.where((s) => s > size);
      return l.isEmpty ? null : l.reduce((a, b) => a < b ? a : b);
    }

    return [
      for (final s in layout.segments)
        if (s.token == null)
          Piece.literal(s.literal)
        else
          Piece.part(
            SpanPart(s.token!, (
              larger(SpanPart._size(s.token!.unit, 0)),
              // only a fraction of microseconds has a second box.
              SpanPart(s.token!, (null, null)).boxes > 1 ? larger(SpanPart._size(s.token!.unit, 1)) : null,
            )),
          ),
    ];
  }

  @override
  String get source => layout.source;

  // 12 hour clocks, years, months and names are not durations.
  @override
  bool get editable => layout.segments.every(
    (s) => switch (s.token?.unit) {
      null || timex.Unit.day || timex.Unit.minute || timex.Unit.second || timex.Unit.separator || timex.Unit.sign => true,
      timex.Unit.hour => !s.token!.twelve,
      timex.Unit.fraction => s.token!.editable,
      _ => false,
    },
  );

  @override
  String? unbounded(core.Duration v) => null;

  // a separator in front of a fraction that shows nothing is not written either.
  @override
  bool hidden(int i, core.Duration v) {
    final next = i + 1 < pieces.length ? pieces[i + 1].part : null;
    final part = pieces[i].part;
    return part is SpanPart && part.token.unit == timex.Unit.separator && next != null && next.format(v).isEmpty;
  }

  @override
  core.Duration edit(core.Duration v) => v;

  @override
  core.Duration commit(core.Duration v) => v;

  @override
  String describe(core.Duration v) => v.toString();
}
