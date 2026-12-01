import { layoutBilling } from '../../layoutBilling'
import mcp from './mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import batchImage from './batchImage'
import mediaStudio from './mediaStudio'
import supportChat from './supportChat'
import activityCenter from './activityCenter'
import admin from './admin'
import misc from './misc'

export default {
  layoutBilling: layoutBilling.en,
  ...mcp,
  ...landing,
  ...common,
  ...dashboard,
  ...batchImage,
  ...mediaStudio,
  ...supportChat,
  ...activityCenter,
  admin,
  ...misc,
}
