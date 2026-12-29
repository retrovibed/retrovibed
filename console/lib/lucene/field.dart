import 'package:collection/collection.dart' show mergeSort;
import 'package:flutter/widgets.dart';
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/typography/timerange.dart' as tr;
import 'ast.dart';
import 'distance.dart';
import 'parser.dart' as lucene_parser;
import 'parser.results.dart';

// why a raw value could not be read as a T, the failure of Field.parse.
class Invalid<T> {
  final String message;
  // how much of the raw value, from the front, was fine. the rest is shown as an error, see QueryController.
  final int valid;
  // a best-effort value of what was fine, shown while it is being typed.
  final T? partial;

  const Invalid(this.message, {this.valid = 0, this.partial});
}

// A typed field definition.
//
// Binds a lucene field name to a setter callback.
// Drives autocomplete suggestions and value parsing — independent of any UI.
abstract class Field<T> {
  final String name;
  final T current;
  final T defaultValue;
  final void Function(T) setter;
  final Widget help;

  const Field(this.name, this.current, this.defaultValue, this.setter, {this.help = ds.HelpScope.None});

  bool get available => current == defaultValue;

  // an example value, shown as ghost text after the field's name until a value is typed, empty for none.
  // see QueryController.
  String get hint => '';

  Field<T> withCurrent(T value);

  /// Returns a Field<T> with the
  ParserResult of(T value);

  /// Returns a Node representation of the provided value for this field.
  Node from(T value);

  // Parse a raw term value string (the part after the colon) into T.
  // Failed with an Invalid when the raw string is unrecognised.
  ds.Maybe<T> parse(String raw);

  // Autocomplete suggestions for the partial string typed after the colon.
  List<Suggestion> suggestions(String partial);

  // widget shown at the top of the autocomplete dropdown.
  // Return null to show only text suggestions.
  Widget render(T value, void Function(T) onChanged) => ds.Empty;

  // When non-null, the field completes immediately at ':' with this value,
  // skipping Value state entirely.
  T? get autocomplete => null;

  // Walk an AST node and call setter if this field owns it.
  // Returns true when the node was consumed.
  bool apply(Node node) {
    return switch (node) {
      Term t when t.field == name => _applyTerm(t.value),
      _ => false,
    };
  }

  bool _applyTerm(String raw) {
    setter(parse(raw).or(defaultValue));
    return true;
  }
}

// A field that matches a lucene Range node and dispatches min/max to two
// sub-fields of the same scalar type.
class RangeField<T> extends Field<({T min, T max})> {
  final Field<T> minField;
  final Field<T> maxField;
  final Widget Function(({T min, T max}))? display;

  const RangeField(
    String name,
    ({T min, T max}) current,
    ({T min, T max}) defaultValue,
    void Function(({T min, T max})) setter,
    this.minField,
    this.maxField, {
    this.display,
    Widget help = ds.HelpScope.None,
  }) : super(name, current, defaultValue, setter, help: help);

  @override
  RangeField<T> withCurrent(({T min, T max}) value) => RangeField(
    name,
    value,
    defaultValue,
    setter,
    minField.withCurrent(value.min),
    maxField.withCurrent(value.max),
    display: display,
    help: help,
  );

  @override
  Node from(({T min, T max}) value) => Range(
    name,
    min: minField.from(value.min) is Term ? (minField.from(value.min) as Term).value : null,
    max: maxField.from(value.max) is Term ? (maxField.from(value.max) as Term).value : null,
  );

  @override
  ds.Maybe<({T min, T max})> parse(String raw) {
    final q = lucene_parser.parse('f:$raw');
    if (q.clauses.isEmpty) return ds.Failed(Invalid<({T min, T max})>('not a range'));
    final node = q.clauses.first.node;
    if (node is! Range) return ds.Failed(Invalid<({T min, T max})>('not a range'));
    return ds.Ok((
      min: node.min != null ? minField.parse(node.min!).or(minField.defaultValue) : current.min,
      max: node.max != null ? maxField.parse(node.max!).or(maxField.defaultValue) : current.max,
    ));
  }

  @override
  List<Suggestion> suggestions(String partial) => const [];

  @override
  ParserResult of(({T min, T max}) value) => ParserResultRange(withCurrent(value));

  @override
  bool apply(Node node) {
    if (node case Range r when r.field == name) {
      final min = r.min != null ? minField.parse(r.min!).or(minField.defaultValue) : current.min;
      final max = r.max != null ? maxField.parse(r.max!).or(maxField.defaultValue) : current.max;
      setter((min: min, max: max));
      return true;
    }
    return false;
  }
}

// A parsed autocomplete suggestion.
class Suggestion {
  final Field field;
  final String label;
  final String completion; // full lucene text to insert, e.g. "date:[NOW-30d TO *]"
  final String? description;

  const Suggestion({
    required this.field,
    required this.label,
    required this.completion,
    this.description,
  });
}

// Pure autocomplete function — stateless, driven by the field list.
List<Suggestion> complete(String partial, List<Field> fields) {
  final colon = partial.indexOf(':');

  if (colon == -1) {
    final prefix = partial.toLowerCase();
    return [
      for (final f in fields)
        if (f.name.startsWith(prefix)) Suggestion(field: f, label: f.name, completion: '${f.name}:'),
    ];
  }

  final fieldName = partial.substring(0, colon);
  final valuePartial = partial.substring(colon + 1);
  final field = fields.where((f) => f.name == fieldName).firstOrNull;
  return field?.suggestions(valuePartial) ?? [];
}

// Apply a fully-parsed Query against a list of field definitions.
List<String> applyQuery(Query query, List<Field> fields) {
  final unmatched = <String>[];
  for (final clause in query.clauses) {
    final consumed = fields.any((f) => f.apply(clause.node));
    if (!consumed) {
      switch (clause.node) {
        case Term t when t.field.isEmpty:
          unmatched.add(t.value);
        default:
          break;
      }
    }
  }
  return unmatched;
}

class Mode extends Field<bool> {
  const Mode(
    String name,
    bool current,
    bool defaultValue,
    void Function(bool) setter, {
    Widget help = ds.HelpScope.None,
  }) : super(name, current, defaultValue, setter, help: help);

  factory Mode.auto(
    String name,
    bool defaultValue,
    void Function(bool) setter, {
    Widget help = ds.HelpScope.None,
  }) {
    return Mode(name, defaultValue, defaultValue, setter, help: help);
  }

  @override
  bool? get autocomplete => !defaultValue;

  @override
  Mode withCurrent(bool value) => Mode(name, value, defaultValue, setter, help: help);

  @override
  Node from(bool value) => Term(name, value.toString());

  @override
  ds.Maybe<bool> parse(String raw) => switch (raw.toLowerCase()) {
    'true' || '1' || 'yes' => const ds.Ok(true),
    'false' || '0' || 'no' => const ds.Ok(false),
    _ => ds.Failed(Invalid<bool>('not a boolean')),
  };

  @override
  List<Suggestion> suggestions(String partial) => [
    Suggestion(field: this, label: 'on', completion: '$name:true'),
    Suggestion(field: this, label: 'off', completion: '$name:false'),
  ].where((s) => s.label.startsWith(partial)).toList();

  @override
  ParserResult of(bool value) {
    return ParserResultMode(Mode(name, value, defaultValue, setter, help: help));
  }
}

class Boolean extends Field<bool> {
  const Boolean(
    String name,
    bool current,
    bool defaultValue,
    void Function(bool) setter, {
    Widget help = ds.HelpScope.None,
  }) : super(name, current, defaultValue, setter, help: help);

  factory Boolean.auto(
    String name,
    bool defaultValue,
    void Function(bool) setter, {
    Widget help = ds.HelpScope.None,
  }) {
    return Boolean(name, defaultValue, defaultValue, setter, help: help);
  }

  @override
  bool? get autocomplete => !defaultValue;

  @override
  Boolean withCurrent(bool value) => Boolean(name, value, defaultValue, setter, help: help);

  @override
  Node from(bool value) => Term(name, value.toString());

  @override
  ds.Maybe<bool> parse(String raw) => switch (raw.toLowerCase()) {
    'true' || '1' || 'yes' => const ds.Ok(true),
    'false' || '0' || 'no' => const ds.Ok(false),
    _ => ds.Failed(Invalid<bool>('not a boolean')),
  };

  @override
  List<Suggestion> suggestions(String partial) => [
    Suggestion(field: this, label: 'on', completion: '$name:true'),
    Suggestion(field: this, label: 'off', completion: '$name:false'),
  ].where((s) => s.label.startsWith(partial)).toList();

  @override
  ParserResult of(bool value) {
    return ParserResultBool(Boolean(name, value, defaultValue, setter, help: help));
  }
}

class Timestamp extends Field<DateTime> {
  // shown by the editor in place of the parts for timex.inf and timex.neginf.
  final Widget inf;
  final Widget ninf;

  const Timestamp(
    String name,
    DateTime current,
    DateTime defaultValue,
    void Function(DateTime) setter, {
    Widget help = ds.HelpScope.None,
    this.inf = ds.Empty,
    this.ninf = ds.Empty,
  }) : super(name, current, defaultValue, setter, help: help);

  factory Timestamp.auto(
    String name,
    DateTime defaultValue,
    void Function(DateTime) setter, {
    Widget help = ds.HelpScope.None,
    Widget inf = ds.Empty,
    Widget ninf = ds.Empty,
  }) {
    return Timestamp(name, defaultValue, defaultValue, setter, help: help, inf: inf, ninf: ninf);
  }

  @override
  // the current value, today at midnight when there is none (neginf or inf), without a zone so it is read,
  // and shown by the Instance, in the local timezone. to the millisecond so its length is fixed.
  String get hint {
    final unset = current == timex.neginf || current == timex.inf;
    final ts = unset
        ? timex.now(utc: false).copyWith(hour: 0, minute: 0, second: 0, millisecond: 0, microsecond: 0)
        : current.toLocal();
    return ts.toIso8601String();
  }

  @override
  Timestamp withCurrent(DateTime value) =>
      Timestamp(name, value, defaultValue, setter, help: help, inf: inf, ninf: ninf);

  @override
  Node from(DateTime value) => Term(name, value.toIso8601String());

  @override
  ds.Maybe<DateTime> parse(String raw) {
    // a complete value is read as it is.
    final exact = DateTime.tryParse(raw);
    if (exact != null) return ds.Ok(exact.toUtc());

    // what is typed replaces the hint from the front, the same as the ghost text,
    // so a partial value like 2026-01 already reads as 2026-01-15T08:00:00.000Z.
    // when that is not a valid value, e.g. a stray separator, the longest typed prefix that is wins.
    final example = hint;
    for (var n = raw.length; n > 0; n--) {
      final filled = n < example.length ? raw.substring(0, n) + example.substring(n) : raw.substring(0, n);
      final parsed = DateTime.tryParse(filled);
      if (parsed == null) continue;

      if (n == raw.length) return ds.Ok(parsed.toUtc());

      return ds.Failed(Invalid<DateTime>('not a time', valid: n, partial: parsed.toUtc()));
    }

    return ds.Failed(Invalid<DateTime>('not a time'));
  }

  @override
  List<Suggestion> suggestions(String partial) => const [];

  @override
  Widget render(DateTime value, void Function(DateTime) onChanged) =>
      ds.inputs.temporal.Instance(value: value, onChanged: onChanged, inf: inf, ninf: ninf);

  @override
  ParserResult of(DateTime value) => ParserResultTimestamp(withCurrent(value));
}

class DateRange extends RangeField<DateTime> {
  static List<({String label, timex.Range range})> get _presets {
    final now = timex.now();
    return [
      (
        label: 'last 7 days',
        range: timex.Range(now.subtract(const Duration(days: 7)), now),
      ),
      (
        label: 'last 30 days',
        range: timex.Range(now.subtract(const Duration(days: 30)), now),
      ),
      (
        label: 'last year',
        range: timex.Range(now.subtract(const Duration(days: 365)), now),
      ),
    ];
  }

  // shown by the editor in place of the parts for timex.inf and timex.neginf, by both the begin and the end.
  final Widget inf;
  final Widget ninf;

  DateRange(
    String name,
    timex.Range v,
    timex.Range defaultValue,
    void Function(timex.Range) setter, {
    Widget help = ds.HelpScope.None,
    this.inf = ds.Empty,
    this.ninf = ds.Empty,
  }) : super(
         name,
         (min: v.begin, max: v.end),
         (min: defaultValue.begin, max: defaultValue.end),
         (p) => setter(timex.Range(p.min, p.max)),
         Timestamp(
           name,
           v.begin,
           defaultValue.begin,
           (d) => setter(timex.Range(d, v.end)),
           inf: inf,
           ninf: ninf,
         ),
         Timestamp(
           name,
           v.end,
           defaultValue.end,
           (d) => setter(timex.Range(v.begin, d)),
           inf: inf,
           ninf: ninf,
         ),
         display: (v) => Row(
           mainAxisSize: MainAxisSize.min,
           children: [
             Text('$name: '),
             tr.TimeRange(timex.Range(v.min, v.max)),
           ],
         ),
         help: help,
       );

  factory DateRange.auto(
    String name,
    timex.Range defaultValue,
    void Function(timex.Range) setter, {
    Widget help = ds.HelpScope.None,
    Widget inf = ds.Empty,
    Widget ninf = ds.Empty,
  }) {
    return DateRange(name, defaultValue, defaultValue, setter, help: help, inf: inf, ninf: ninf);
  }

  @override
  String get hint => '[2027-01-01T00:00:00.000Z TO 2027-12-31T23:59:59.999Z]';

  @override
  DateRange withCurrent(({DateTime min, DateTime max}) value) => DateRange(
    name,
    timex.Range(value.min, value.max),
    timex.Range(defaultValue.min, defaultValue.max),
    (r) => setter((min: r.begin, max: r.end)),
    help: help,
    inf: inf,
    ninf: ninf,
  );

  @override
  Node from(({DateTime min, DateTime max}) value) => Range(
    name,
    min: value.min.toIso8601String(),
    max: value.max == timex.inf ? null : value.max.toIso8601String(),
  );

  @override
  List<Suggestion> suggestions(String partial) => [
    for (final p in _presets)
      if (p.label.contains(partial))
        Suggestion(
          field: this,
          label: p.label,
          completion: '$name:[${p.range.begin.toIso8601String()} TO ${p.range.end.toIso8601String()}]',
        ),
  ];

  @override
  Widget render(
    ({DateTime min, DateTime max}) value,
    void Function(({DateTime min, DateTime max})) onChanged,
  ) {
    return ds.inputs.temporal.RangeCalendar(
      value: timex.Range(value.min, value.max),
      onChanged: (r) => onChanged((min: r.begin, max: r.end)),
      layout: timex.Layout.datetime,
      inf: inf,
      ninf: ninf,
    );
  }
}

class Number extends Field<num> {
  const Number(
    String name,
    num v,
    num defaultValue,
    void Function(num) setter, {
    Widget help = ds.HelpScope.None,
  }) : super(name, v, defaultValue, setter, help: help);

  factory Number.auto(
    String name,
    num defaultValue,
    void Function(num) setter, {
    Widget help = ds.HelpScope.None,
  }) {
    return Number(name, defaultValue, defaultValue, setter, help: help);
  }

  @override
  String get hint => '10';

  @override
  Number withCurrent(num value) => Number(name, value, defaultValue, setter, help: help);

  @override
  Node from(num value) => Term(name, value.toString());

  @override
  ds.Maybe<num> parse(String raw) {
    final parsed = num.tryParse(raw.replaceFirst(RegExp(r'^[><=]+'), ''));
    return parsed == null ? ds.Failed(Invalid<num>('not a number')) : ds.Ok(parsed);
  }

  @override
  List<Suggestion> suggestions(String partial) => const [];

  @override
  ParserResult of(num value) {
    return ParserResultNumeric(Number(name, value, defaultValue, setter, help: help));
  }
}

class Elapsed extends Field<Duration> {
  static final _presets = [
    (label: '30 min', duration: const Duration(minutes: 30)),
    (label: '60 min', duration: const Duration(minutes: 60)),
    (label: '90 min', duration: const Duration(minutes: 90)),
    (label: '2 hours', duration: const Duration(hours: 2)),
  ];

  const Elapsed(
    String name,
    Duration v,
    Duration defaultValue,
    void Function(Duration) setter, {
    Widget help = ds.HelpScope.None,
  }) : super(name, v, defaultValue, setter, help: help);

  factory Elapsed.auto(
    String name,
    Duration defaultValue,
    void Function(Duration) setter, {
    Widget help = ds.HelpScope.None,
  }) {
    return Elapsed(name, defaultValue, defaultValue, setter, help: help);
  }

  @override
  String get hint => 'PT192H30M15.123456S';

  @override
  Elapsed withCurrent(Duration value) => Elapsed(name, value, defaultValue, setter, help: help);

  @override
  Node from(Duration value) {
    return Term(name, timex.durations.iso8601(value));
  }

  @override
  ds.Maybe<Duration> parse(String raw) {
    final parsed = timex.durations.tryParse(raw, fallback: null);
    return parsed == null ? ds.Failed(Invalid<Duration>('not a duration')) : ds.Ok(parsed);
  }

  @override
  List<Suggestion> suggestions(String partial) => [
    for (final p in _presets)
      if (p.label.contains(partial))
        Suggestion(
          field: this,
          label: p.label,
          completion: '$name:${timex.durations.iso8601(p.duration)}',
        ),
  ];

  @override
  ParserResult of(Duration value) {
    return ParserResultDuration(Elapsed(name, value, defaultValue, setter, help: help));
  }
}

// A genre, the value is the genre's uuid (see genres.dart), the name of it may also be typed.
// which genres apply is decided by the options, i.e. music genres for audio, tv/movie genres for video.
class Genre extends Field<String> {
  // genre slug to uuid.
  final Map<String, String> options;

  // called with the genre uuid when its chip is removed. the setter alone only sees the default value
  // on removal, which can't say which of several genres went away.
  final void Function(String)? remove;

  const Genre(
    String name,
    String v,
    String defaultValue,
    void Function(String) setter, {
    required this.options,
    this.remove,
    Widget help = ds.HelpScope.None,
  }) : super(name, v, defaultValue, setter, help: help);

  factory Genre.auto(
    String name,
    void Function(String) setter, {
    required Map<String, String> options,
    void Function(String)? remove,
    Widget help = ds.HelpScope.None,
  }) {
    return Genre(name, '', '', setter, options: options, remove: remove, help: help);
  }

  // the name of the current genre, falls back to the raw value.
  String get slug => options.entries.where((e) => e.value == current).map((e) => e.key).firstOrNull ?? current;

  @override
  bool get available => true;

  @override
  String get hint => options.keys.firstOrNull ?? '';

  @override
  Genre withCurrent(String value) =>
      Genre(name, value, defaultValue, setter, options: options, remove: remove, help: help);

  @override
  Node from(String value) => Term(name, value);

  @override
  ds.Maybe<String> parse(String raw) {
    final v = raw.toLowerCase();
    if (options.containsValue(v)) return ds.Ok(v);
    final byname = options[v];
    if (byname != null) return ds.Ok(byname);
    return ds.Failed(Invalid<String>('not a genre'));
  }

  @override
  List<Suggestion> suggestions(String partial) {
    final List<String> candidates = options.keys.toList();

    // a stable sort, candidates that are equally close keep their order.
    mergeSort(candidates, compare: distance(partial.toLowerCase()));

    return [
      for (final slug in candidates) Suggestion(field: this, label: slug, completion: '$name:${options[slug]}'),
    ];
  }

  @override
  ParserResult of(String value) => ParserResultGenre(withCurrent(value));
}

// A media type, i.e. video/webm. a bare type like video is also accepted, it matches every subtype.
class Mimetype extends Field<String> {
  static final _valid = RegExp(r"^[a-z0-9][a-z0-9!#$&^_.+-]*(/[a-z0-9!#$&^_.+-]*)?$", caseSensitive: false);

  const Mimetype(
    String name,
    String v,
    String defaultValue,
    void Function(String) setter, {
    Widget help = ds.HelpScope.None,
  }) : super(name, v, defaultValue, setter, help: help);

  factory Mimetype.auto(
    String name,
    void Function(String) setter, {
    Widget help = ds.HelpScope.None,
  }) {
    return Mimetype(name, '', '', setter, help: help);
  }

  @override
  String get hint => 'video/webm';

  @override
  Mimetype withCurrent(String value) => Mimetype(name, value, defaultValue, setter, help: help);

  @override
  Node from(String value) => Term(name, value);

  @override
  ds.Maybe<String> parse(String raw) {
    return _valid.hasMatch(raw) ? ds.Ok(raw.toLowerCase()) : ds.Failed(Invalid<String>('not a mimetype'));
  }

  @override
  List<Suggestion> suggestions(String partial) {
    final List<String> candidates = [
      mimex.video,
      mimex.audio,
      mimex.image,
      ...mimex.videos,
      ...mimex.audios,
      ...mimex.images,
    ];

    // a stable sort, candidates that are equally close keep their order.
    mergeSort(candidates, compare: distance(partial.toLowerCase()));

    return [
      for (final m in candidates) Suggestion(field: this, label: m, completion: '$name:$m'),
    ];
  }

  @override
  ParserResult of(String value) => ParserResultMimetype(withCurrent(value));
}
