import 'package:retrovibed/billing/plan.summary.dart';
import 'package:retrovibed/community/community.pb.dart';

PublishMode maxPublishMode(String planId) {
  final List<PlanSummary> syndicated = [family(), premium(), founder(), personal4()];
  final List<PlanSummary> listable = [personal()];
  if (syndicated.any((p) => p.id == planId)) return PublishMode.SYNDICATED;
  if (listable.any((p) => p.id == planId)) return PublishMode.LISTED;
  return PublishMode.UNLISTED;
}

// the mode content is published with: the requested mode, limited to what the plan allows.
PublishMode effectivePublishMode(PublishMode requested, String planId) {
  final max = maxPublishMode(planId);
  return requested.value > max.value ? max : requested;
}

String publishModeLabel(PublishMode mode) => switch (mode) {
  PublishMode.LISTED => 'Listed',
  PublishMode.SYNDICATED => 'Syndicated',
  _ => 'Unlisted',
};
