import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Span', () {
    test('the parts know the next larger part of the layout', () {
      final span = template.Span(timex.Layout('15:04:05'));
      final parts = span.pieces.map((p) => p.part).whereType<template.SpanPart>().toList();

      expect(parts.map((p) => p.token.unit), [timex.Unit.hour, timex.Unit.minute, timex.Unit.second]);
      expect(parts[0].above, (null, null));
      expect(parts[1].above, (3600000000, null));
      expect(parts[2].above, (60000000, null));
    });

    test('the parts do not depend on the order of the layout', () {
      final span = template.Span(timex.Layout('05:04:15'));
      final parts = span.pieces.map((p) => p.part).whereType<template.SpanPart>().toList();

      expect(parts[0].above, (60000000, null));
      expect(parts[2].above, (null, null));
    });

    test('the parts skip the larger parts the layout does not have', () {
      final span = template.Span(timex.Layout('02d 05s'));
      final parts = span.pieces.map((p) => p.part).whereType<template.SpanPart>().toList();

      expect(parts[1].above, (86400000000, null));
    });

    test('a fraction has a box for the milliseconds and the microseconds', () {
      final span = template.Span(timex.Layout('05.000000'));
      final fraction = span.pieces.map((p) => p.part).whereType<template.SpanPart>().last;

      expect(fraction.boxes, 2);
      expect(fraction.above, (1000000, 1000));
    });

    test('keeps the literals of the layout', () {
      final span = template.Span(timex.Layout('02d 15h'));

      expect(span.pieces.map((p) => p.literal), ['', 'd ', '', 'h']);
    });
  });
}
