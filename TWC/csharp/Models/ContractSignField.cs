// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 电子合同签署盖章区
    public class ContractSignField : TeaModel {
        // 电子合同用户ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>faea8237c61a4fdea864ee8d7621e14f</para>
        /// </summary>
        [NameInMap("account_id")]
        [Validation(Required=true)]
        public string AccountId { get; set; }

        // 电子合同文档ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>fe7df2f477d649c18ebcfdfffeba253d</para>
        /// </summary>
        [NameInMap("file_id")]
        [Validation(Required=true)]
        public string FileId { get; set; }

        // 电子合同签署区id
        /// <summary>
        /// <b>Example:</b>
        /// <para>b76b69d5b48d4f689cae997e42809ac4</para>
        /// </summary>
        [NameInMap("signfield_id")]
        [Validation(Required=true)]
        public string SignfieldId { get; set; }

    }

}
