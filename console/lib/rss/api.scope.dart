import 'package:material_ui/material_ui.dart';
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class APIRSS {
  final apid.FnRSSSearch search;
  final apid.FnRSSCreate create;
  final apid.FnRSSRefresh refresh;
  final apid.FnRSSDelete delete;

  const APIRSS({
    this.search = apid.search,
    this.create = apid.create,
    this.refresh = apid.refresh,
    this.delete = apid.delete,
  });

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIRSS.fake({
    this.search = apifake.rss.search,
    this.create = apifake.rss.create,
    this.refresh = apifake.rss.refresh,
    this.delete = apifake.rss.delete,
  });
}

class ScopeRSS extends InheritedWidget {
  static const ScopeRSS real = ScopeRSS(api: APIRSS(), child: SizedBox());
  final APIRSS api;

  const ScopeRSS({required this.api, required super.child, super.key});

  // faked unless overridden:
  //   ScopeRSS.fake(ListSearchable(), rss: APIRSS.fake(search: _mock))
  factory ScopeRSS.fake(
    Widget child, {
    Key? key,
    APIRSS rss = const APIRSS.fake(),
  }) {
    return ScopeRSS(key: key, api: rss, child: child);
  }

  @override
  bool updateShouldNotify(ScopeRSS old) => false;
}

extension APIRSSContext on BuildContext {
  // the nearest ScopeRSS, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  APIRSS get apirss => getInheritedWidgetOfExactType<ScopeRSS>()?.api ?? ScopeRSS.real.api;
}
