import 'package:material_ui/material_ui.dart';
import '../modals.dart' as modals;
import 'scope.dart';

// GatedIntercept renders [child] behind an invisible tap-catcher until
// [cacheid] has been set in the nearest [GatedScope]. Tapping shows [overlay]
// (built with a `complete` callback) as a confirmation modal. Once the user
// accepts (`complete(true)`), the choice is persisted and the catcher is
// dropped — that gating tap is consumed, not replayed, so the next tap
// reaches [child]'s own handling directly. Once acknowledged (including on
// first build), no catcher is rendered at all and [child] receives taps
// natively.
class GatedIntercept extends StatelessWidget {
  final Widget child;
  final Widget Function(void Function(bool proceed) complete) overlay;
  final String cacheid;

  const GatedIntercept(
    this.child, {
    super.key,
    required this.cacheid,
    required this.overlay,
  });

  @override
  Widget build(BuildContext context) {
    final storage = context.gated;

    return StreamBuilder<bool>(
      initialData: storage.get(cacheid),
      stream: storage.watch(cacheid),
      builder: (context, seen) {
        if (seen.data!) {
          return child;
        }

        return Stack(
          children: [
            child,
            Positioned.fill(
              child: GestureDetector(
                behavior: HitTestBehavior.opaque,
                onTap: () async {
                  final proceed = await modals.asyncfn<bool>(
                    context,
                    (completion) => overlay(completion.complete),
                  );

                  if (proceed != true) return;

                  storage.set(cacheid, true);
                },
              ),
            ),
          ],
        );
      },
    );
  }
}
