import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:intl/intl.dart' as intl;
import 'package:iso_duration_parser/iso_duration_parser.dart' as derp;

final DateTime inf = DateTime.fromMillisecondsSinceEpoch(253402300799999, isUtc: true).toUtc();
final DateTime epoch = DateTime.fromMillisecondsSinceEpoch(0, isUtc: true).toUtc();
final DateTime neginf = DateTime.utc(0, 1, 1, 1, 1, 1); // matches backend timex.RFC3339NegInf()

class durations {
  // nanoseconds converts a golang time.Duration (nanoseconds) into a Duration.
  static Duration nanoseconds(fixnum.Int64 n) {
    return Duration(microseconds: (n ~/ 1000).toInt());
  }

  // toNanoseconds converts a Duration into a golang time.Duration (nanoseconds).
  static fixnum.Int64 toNanoseconds(Duration d) {
    return fixnum.Int64(d.inMicroseconds) * 1000;
  }

  static Duration? tryParse(
    String input, {
    Duration? fallback = const Duration(),
  }) {
    var tmp = derp.IsoDuration.tryParse(input);
    var ts = now();
    return tmp?.withDate(ts).difference(ts) ?? fallback;
  }

  static String iso8601(Duration input) {
    final isoDuration = derp.IsoDuration(
      days: input.inDays.toDouble(),
      hours: input.inHours.remainder(24),
      minutes: input.inMinutes.remainder(60),
      // with the fraction, down to the microsecond.
      seconds: input.inMicroseconds.remainder(Duration.microsecondsPerMinute) / Duration.microsecondsPerSecond,
    );

    return isoDuration.toIso();
  }
}

// the parts of a time a layout token stands for.
enum Unit {
  year,
  year2,
  month,
  monthName,
  monthAbbr,
  weekday,
  weekdayAbbr,
  day,
  hour,
  minute,
  second,
  // the '.' or ',' before a fraction.
  separator,
  fraction,
  meridiem,
  // ± is the sign of a duration, a time has none.
  sign,
}

// one token of a layout, text is exactly as written (2006, 01, _2, .000, PM).
class Token {
  final Unit unit;
  final String text;

  const Token(this.unit, this.text);

  // the digits of a fraction token, 000 is 3.
  int get digits => text.length;

  // 03 and 3 are the 12 hour clock, 15 the 24 hour one.
  bool get twelve => unit == Unit.hour && text != '15';

  // the text of a meridiem token, PM and AM or pm and am as the layout wrote it.
  String meridiem(bool pm) {
    final s = pm ? 'PM' : 'AM';
    return text == 'pm' ? s.toLowerCase() : s;
  }

  // 01, 02, 03, 04, 05 and 15 are always 2 digits, 1, 2, 3, 4, 5 and _2 are 1 or 2.
  bool get padded => text.startsWith('0') || text == '15';

  // 999 drops trailing zeros (and the separator before it when nothing is left), 000 keeps them.
  bool get trim => unit == Unit.fraction && text[0] == '9';

  // edit mode has a box for the numeric tokens, names and the 2 digit year can only be displayed.
  bool get editable => switch (unit) {
    Unit.year2 || Unit.monthName || Unit.monthAbbr || Unit.weekday || Unit.weekdayAbbr => false,
    Unit.fraction => digits % 3 == 0,
    _ => true,
  };

  String format(DateTime d) {
    switch (unit) {
      case Unit.year:
        return d.year.toString().padLeft(4, '0');
      case Unit.year2:
        return (d.year % 100).toString().padLeft(2, '0');
      case Unit.month:
        return _number(d.month);
      case Unit.monthName:
        return intl.DateFormat('MMMM').format(d);
      case Unit.monthAbbr:
        return intl.DateFormat('MMM').format(d);
      case Unit.weekday:
        return intl.DateFormat('EEEE').format(d);
      case Unit.weekdayAbbr:
        return intl.DateFormat('EEE').format(d);
      case Unit.day:
        return _number(d.day);
      case Unit.hour:
        return _number(twelve ? (d.hour % 12 == 0 ? 12 : d.hour % 12) : d.hour);
      case Unit.minute:
        return _number(d.minute);
      case Unit.second:
        return _number(d.second);
      case Unit.meridiem:
        return meridiem(d.hour >= 12);
      case Unit.fraction:
        // the fractional seconds as 6 digits, longer fractions are zero extended.
        final micros = (d.millisecond * 1000 + d.microsecond).toString().padLeft(6, '0').padRight(digits, '0');
        final s = micros.substring(0, digits);
        return trim ? s.replaceFirst(RegExp(r'0+$'), '') : s;
      case Unit.separator || Unit.sign:
        return text;
    }
  }

  // edited as a number, the 12 hour clock's hour is 1-12 and a fraction has a box per 3 digits.
  bool get numeric => switch (unit) {
    Unit.year || Unit.month || Unit.day || Unit.hour || Unit.minute || Unit.second || Unit.fraction => true,
    _ => false,
  };

  // the part of d this token edits as a number, chunk 0 of a fraction is the milliseconds and 1 the microseconds,
  // a meridiem is 1 for pm.
  int value(DateTime d, {int chunk = 0}) => switch (unit) {
    Unit.year => d.year,
    Unit.month => d.month,
    Unit.day => d.day,
    Unit.hour => twelve ? (d.hour % 12 == 0 ? 12 : d.hour % 12) : d.hour,
    Unit.minute => d.minute,
    Unit.second => d.second,
    Unit.fraction => chunk == 0 ? d.millisecond : d.microsecond,
    Unit.meridiem => d.hour >= 12 ? 1 : 0,
    _ => 0,
  };

  // d with that part set to v, completes with a FormatException when it can't be there:
  // month 13, Feb 30, an hour daylight saving skips.
  Future<DateTime> set(DateTime d, int v, {int chunk = 0}) async {
    final i = switch (unit) {
      Unit.year => 0,
      Unit.month => 1,
      Unit.day => 2,
      Unit.hour || Unit.meridiem => 3,
      Unit.minute => 4,
      Unit.second => 5,
      Unit.fraction => 6 + chunk,
      _ => -1,
    };
    if (i < 0) throw FormatException('${unit.name} cannot be set');

    final f = [d.year, d.month, d.day, d.hour, d.minute, d.second, d.millisecond, d.microsecond];
    f[i] = switch (unit) {
      Unit.meridiem => d.hour % 12 + (v == 1 ? 12 : 0),
      Unit.hour when twelve => v % 12 + (d.hour >= 12 ? 12 : 0),
      _ => v,
    };

    final n = DateTime(f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7]);
    // every field must survive, a unit that does not fit moves the others (Feb 29 of a non leap year is Mar 1).
    final g = [n.year, n.month, n.day, n.hour, n.minute, n.second, n.millisecond, n.microsecond];
    if (g.indexed.any((e) => e.$2 != f[e.$1]))
      throw FormatException('$v is not a valid ${unit.name} for ${d.year}/${d.month}/${d.day}');
    return n;
  }

  // '01' and '15' pad with zeros, '_2' with a space, '1' and '2' do not pad.
  String _number(int v) {
    if (padded) return v.toString().padLeft(2, '0');
    if (text.startsWith('_')) return v.toString().padLeft(2, ' ');
    return v.toString();
  }
}

// either a literal run of the layout, or a token.
class Segment {
  final String literal;
  final Token? token;

  const Segment.literal(this.literal) : token = null;
  const Segment.token(Token this.token) : literal = '';
}

// a golang time layout, written with the reference time Mon Jan 2 15:04:05 2006,
// 2006/01/02 15:04:05.000 is 2027/01/15 08:30:45.123. zones are not supported.
class Layout {
  static const String date = '2006/01/02';
  static const String time = '15:04:05';
  static const String datetime = '2006/01/02 15:04:05';
  static const String datetimeMilli = '2006/01/02 15:04:05.000';
  static const String datetimeMicro = '2006/01/02 15:04:05.000000';

  final String source;
  final List<Segment> segments;

  const Layout._(this.source, this.segments);

  factory Layout(String source) {
    final segments = <Segment>[];
    final literal = StringBuffer();

    void flush() {
      if (literal.isEmpty) return;
      segments.add(Segment.literal(literal.toString()));
      literal.clear();
    }

    var i = 0;
    while (i < source.length) {
      final token = _next(source, i);
      if (token == null) {
        literal.write(source[i]);
        i++;
        continue;
      }
      flush();
      i += token.text.length;
      if (token.unit == Unit.fraction) {
        // golang writes the separator with the digits, here it is its own token.
        segments.add(Segment.token(Token(Unit.separator, token.text[0])));
        segments.add(Segment.token(Token(Unit.fraction, token.text.substring(1))));
        continue;
      }
      segments.add(Segment.token(token));
    }
    flush();

    return Layout._(source, segments);
  }

  // every token can be edited.
  bool get editable => segments.every((s) => s.token?.editable ?? true);

  // formats d as is, callers pass the local time.
  String format(DateTime d) {
    final out = StringBuffer();
    for (var i = 0; i < segments.length; i++) {
      final t = segments[i].token;
      // a 999 fraction with nothing left drops its separator too.
      if (t != null && t.unit == Unit.separator && _bare(i, d)) {
        i++;
        continue;
      }
      out.write(t?.format(d) ?? segments[i].literal);
    }
    return out.toString();
  }

  // the separator at segments[i] is followed by a 999 fraction that has nothing left for d.
  bool _bare(int i, DateTime d) {
    final next = i + 1 < segments.length ? segments[i + 1].token : null;
    return next != null && next.trim && next.format(d).isEmpty;
  }

  // the inverse of format, value written in this layout as a local time.
  // parts the layout does not have come from base (local), the sub-second ones become zero.
  // null when value does not match, is not a real time (month 13, Feb 30, a DST gap),
  // or the layout has names (Jan, Monday), which cannot be parsed.
  DateTime? parse(String value, {DateTime? base}) {
    final b = base ?? DateTime(0);
    var year = b.year;
    var month = b.month;
    var day = b.day;
    var hour = b.hour;
    var minute = b.minute;
    var second = b.second;
    var micros = 0;
    int? hour12;
    var pm = b.hour >= 12;
    var i = 0;

    // min to max digits at i.
    String? take(int min, int max) {
      var j = i;
      while (j < value.length && j - i < max && value.codeUnitAt(j) >= 0x30 && value.codeUnitAt(j) <= 0x39) {
        j++;
      }
      if (j - i < min) return null;
      final s = value.substring(i, j);
      i = j;
      return s;
    }

    int? number(Token t) {
      if (t.text.startsWith('_') && i < value.length && value[i] == ' ') i++;
      final s = t.padded ? take(2, 2) : take(1, 2);
      return s == null ? null : int.parse(s);
    }

    for (var n = 0; n < segments.length; n++) {
      final s = segments[n];
      final t = s.token;
      if (t == null) {
        if (!value.startsWith(s.literal, i)) return null;
        i += s.literal.length;
        continue;
      }

      switch (t.unit) {
        case Unit.monthName || Unit.monthAbbr || Unit.weekday || Unit.weekdayAbbr || Unit.sign:
          return null;
        case Unit.year:
          final v = take(4, 4);
          if (v == null) return null;
          year = int.parse(v);
        case Unit.year2:
          final v = take(2, 2);
          if (v == null) return null;
          // the same pivot as golang, 69-99 is 19xx and 00-68 is 20xx.
          year = int.parse(v) >= 69 ? 1900 + int.parse(v) : 2000 + int.parse(v);
        case Unit.month:
          final v = number(t);
          if (v == null) return null;
          month = v;
        case Unit.day:
          final v = number(t);
          if (v == null) return null;
          day = v;
        case Unit.hour:
          final v = number(t);
          if (v == null) return null;
          if (t.twelve) {
            hour12 = v;
          } else {
            hour = v;
          }
        case Unit.minute:
          final v = number(t);
          if (v == null) return null;
          minute = v;
        case Unit.second:
          final v = number(t);
          if (v == null) return null;
          second = v;
        case Unit.meridiem:
          final w = value.length >= i + 2 ? value.substring(i, i + 2) : '';
          if (w == t.meridiem(true)) {
            pm = true;
          } else if (w == t.meridiem(false)) {
            pm = false;
          } else {
            return null;
          }
          i += 2;
        case Unit.separator:
          if (value.startsWith(t.text, i)) {
            i++;
            continue;
          }
          // a 999 fraction may be absent, with its separator.
          final next = n + 1 < segments.length ? segments[n + 1].token : null;
          if (next == null || !next.trim) return null;
          n++;
        case Unit.fraction:
          final f = take(t.trim ? 1 : t.digits, t.digits);
          if (f == null) return null;
          micros = int.parse(f.padRight(6, '0').substring(0, 6));
      }
    }

    if (i != value.length) return null;

    if (hour12 != null) {
      if (hour12 < 1 || hour12 > 12) return null;
      hour = hour12 % 12 + (pm ? 12 : 0);
    }

    final ts = DateTime(year, month, day, hour, minute, second, micros ~/ 1000, micros % 1000);
    final valid =
        ts.year == year &&
        ts.month == month &&
        ts.day == day &&
        ts.hour == hour &&
        ts.minute == minute &&
        ts.second == second &&
        ts.millisecond * 1000 + ts.microsecond == micros;
    return valid ? ts : null;
  }

  // the token starting at source[i], the same chunks as golang's time package.
  static Token? _next(String source, int i) {
    bool at(String s) => source.startsWith(s, i);

    switch (source[i]) {
      case 'J':
        if (at('January')) return const Token(Unit.monthName, 'January');
        if (at('Jan')) return const Token(Unit.monthAbbr, 'Jan');
      case 'M':
        if (at('Monday')) return const Token(Unit.weekday, 'Monday');
        if (at('Mon')) return const Token(Unit.weekdayAbbr, 'Mon');
      case '0':
        if (at('01')) return const Token(Unit.month, '01');
        if (at('02')) return const Token(Unit.day, '02');
        if (at('03')) return const Token(Unit.hour, '03');
        if (at('04')) return const Token(Unit.minute, '04');
        if (at('05')) return const Token(Unit.second, '05');
        if (at('06')) return const Token(Unit.year2, '06');
      case '1':
        if (at('15')) return const Token(Unit.hour, '15');
        return const Token(Unit.month, '1');
      case '2':
        if (at('2006')) return const Token(Unit.year, '2006');
        return const Token(Unit.day, '2');
      case '_':
        if (at('_2') && !at('_2006')) return const Token(Unit.day, '_2');
      case '3':
        return const Token(Unit.hour, '3');
      case '4':
        return const Token(Unit.minute, '4');
      case '5':
        return const Token(Unit.second, '5');
      case '±':
        return const Token(Unit.sign, '±');
      case 'P':
        if (at('PM')) return const Token(Unit.meridiem, 'PM');
      case 'p':
        if (at('pm')) return const Token(Unit.meridiem, 'pm');
      case '.' || ',':
        // a run of 0s or 9s not followed by another digit.
        if (i + 1 >= source.length || (source[i + 1] != '0' && source[i + 1] != '9')) return null;
        final c = source[i + 1];
        var j = i + 1;
        while (j < source.length && source[j] == c) {
          j++;
        }
        if (j < source.length && RegExp(r'[0-9]').hasMatch(source[j])) return null;
        return Token(Unit.fraction, source.substring(i, j));
    }
    return null;
  }
}

class Range {
  final DateTime begin;
  final DateTime end;

  const Range(this.begin, this.end);

  factory Range.latest(Duration d) {
    final ts = now();
    return Range(ts.subtract(d), ts);
  }

  factory Range.everything() {
    return Range(neginf, now());
  }

  @override
  bool operator ==(Object other) =>
      identical(this, other) || other is Range && begin == other.begin && end == other.end;

  @override
  int get hashCode => Object.hash(begin, end);
}

// ts that is empty or can't be parsed is empty, neginf when that is not given.
DateTime iso8601(String ts, {DateTime? empty}) {
  return DateTime.tryParse(ts)?.toUtc() ?? empty ?? neginf;
}

String formatISO8601(DateTime ts) {
  return ts.toIso8601String();
}

DateTime now({bool utc = true}) {
  final ts = DateTime.now();
  return utc ? ts.toUtc() : ts;
}

DateTime min(Iterable<DateTime> dates, {DateTime? fallback}) {
  if (dates.isEmpty) {
    return neginf;
  }

  DateTime m = inf;

  for (DateTime date in dates) {
    if (!date.isBefore(m)) {
      continue;
    }

    m = date;
  }

  return m;
}

DateTime max(Iterable<DateTime> dates, {DateTime? fallback}) {
  if (dates.isEmpty) {
    return inf;
  }

  DateTime m = neginf;

  for (DateTime date in dates) {
    if (!date.isAfter(m)) {
      continue;
    }

    m = date;
  }

  return m;
}
