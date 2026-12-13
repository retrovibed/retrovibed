import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('TokenAvailable.available', () {
    test('is false for the pending placeholder', () {
      expect(meta.authz.pending.available, isFalse);
    });

    test('is false when exp is unset', () {
      expect(meta.Token(localOnly: true).available, isFalse);
    });

    test('is true when exp is set', () {
      expect(meta.Token(exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600)).available, isTrue);
    });

    testWidgets('is true for a token yielded by fakeWith, with exp in seconds', (tester) async {
      BuildContext? captured;

      await tester.pumpApp(
        Builder(
          builder: (context) {
            captured = context;
            return const SizedBox();
          },
        ),
      );
      await tester.pumpAndSettle();

      final token = captured!.authz.meta.token;
      expect(token.available, isTrue);
      expect(token.exp.toInt(), lessThan(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 7200));
    });
  });
}
