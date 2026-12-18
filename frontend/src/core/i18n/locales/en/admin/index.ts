import migration from './migration'
import overview from './overview'
import commerce from './commerce'
import channels from './channels'
import accounts from './accounts'
import resources from './resources'
import ops from './ops'
import settings from './settings'
import audit from './audit'
import promptAudit from './promptAudit'
import cluster from './cluster'
import ingressRisk from './ingressRisk'
import egress from './egress'
import customModelConfig from './customModelConfig'
import plugins from './plugins'
import accountInspection from './accountInspection'
import stateDiagnostics from './stateDiagnostics'
import routingSchemes from './routingSchemes'
import adminAccessKeys from './adminAccessKeys'

export default {
  adminAccessKeys,
  commerce,
  ...overview,
  migration,
  ...channels,
  ...accounts,
  ...resources,
  ...ops,
  ...settings,
  ...audit,
  ...promptAudit,
  ...cluster,
  ...ingressRisk,
  ...egress,
  ...accountInspection,
  customModelConfig,
  plugins,
  ...stateDiagnostics,
  ...routingSchemes,
}
