// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    public class UpdateBlockchainBotIotsuccessExpertRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 云实例ID，认证租户内归属校验
        [NameInMap("instance_id")]
        [Validation(Required=true)]
        public string InstanceId { get; set; }

        // 专家插件ID
        [NameInMap("expert_id")]
        [Validation(Required=true)]
        public string ExpertId { get; set; }

        // 更新时携带的乐观修订号
        [NameInMap("expected_revision")]
        [Validation(Required=true)]
        public string ExpectedRevision { get; set; }

        // 专家名称
        [NameInMap("name")]
        [Validation(Required=true)]
        public string Name { get; set; }

        // 专家说明
        [NameInMap("description")]
        [Validation(Required=false)]
        public string Description { get; set; }

        // 本轮召唤时注入主Agent的专家指令
        [NameInMap("instructions")]
        [Validation(Required=true)]
        public string Instructions { get; set; }

        // 已授权Skill资产引用，去重数组，允许为空
        [NameInMap("skill_plugin_ids")]
        [Validation(Required=false)]
        public List<string> SkillPluginIds { get; set; }

        // 已授权MCP资产引用，去重数组，允许为空
        [NameInMap("mcp_plugin_ids")]
        [Validation(Required=false)]
        public List<string> McpPluginIds { get; set; }

    }

}
