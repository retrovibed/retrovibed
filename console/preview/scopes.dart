import 'package:material_ui/material_ui.dart';

import 'package:retrovibed/billing.dart' as billing;
import 'package:retrovibed/community.dart' as community;
import 'package:retrovibed/ddisc.dart' as ddisc;
import 'package:retrovibed/debug.dart' as debug;
import 'package:retrovibed/filesystem.dart' as filesystem;
import 'package:retrovibed/library.dart' as medialib;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/remote.dart' as remote;
import 'package:retrovibed/rss.dart' as rss;
import 'package:retrovibed/storage.dart' as storage;
import 'package:retrovibed/wireguard.dart' as wireguard;

// every api scope faked with its default api.dev.dart data. a preview of a
// widget that calls an api no scope here fakes would reach the real network.
class PreviewScopes extends StatelessWidget {
  final Widget child;
  const PreviewScopes(this.child, {super.key});

  @override
  Widget build(BuildContext context) {
    return medialib.ScopeLibrary.fake(
      media.ScopeMedia.fake(
        meta.ScopeMeta.fake(
          community.ScopeCommunity.fake(
            remote.ScopeRemote.fake(
              billing.ScopeBilling.fake(
                filesystem.ScopeFilesystem.fake(
                  wireguard.ScopeWireguard.fake(
                    rss.ScopeRSS.fake(
                      storage.ScopeSettings.fake(
                        ddisc.ScopeDDisc.fake(
                          debug.ScopeDiagnostics.fake(child),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
