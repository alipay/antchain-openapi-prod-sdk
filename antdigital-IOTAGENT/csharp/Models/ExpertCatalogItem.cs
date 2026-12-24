// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // 专家目录摘要
    public class ExpertCatalogItem : TeaModel {
        // 专家ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>expert_xxxxxxxx</para>
        /// </summary>
        [NameInMap("expert_id")]
        [Validation(Required=true)]
        public string ExpertId { get; set; }

        // 专家名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>客服专家</para>
        /// </summary>
        [NameInMap("name")]
        [Validation(Required=true)]
        public string Name { get; set; }

        // 专家说明
        [NameInMap("description")]
        [Validation(Required=false)]
        public string Description { get; set; }

    }

}
