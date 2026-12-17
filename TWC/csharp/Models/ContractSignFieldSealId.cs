// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 签署区列表包含印章id数据
    public class ContractSignFieldSealId : TeaModel {
        // 文件file id
        /// <summary>
        /// <b>Example:</b>
        /// <para>0178c086a740475caf516f37901352b3</para>
        /// </summary>
        [NameInMap("file_id")]
        [Validation(Required=false)]
        public string FileId { get; set; }

        // 流程id
        /// <summary>
        /// <b>Example:</b>
        /// <para>1b6b68e44d834f5982cf1959fd9782c3</para>
        /// </summary>
        [NameInMap("flow_id")]
        [Validation(Required=false)]
        public string FlowId { get; set; }

        // 印章id
        /// <summary>
        /// <b>Example:</b>
        /// <para>8a8b26de-b15e-4791-ae89-e75d928155cc</para>
        /// </summary>
        [NameInMap("seal_id")]
        [Validation(Required=false)]
        public string SealId { get; set; }

        // 印章类型，支持多种类型时逗号分割，0-手绘印章，1-模版印章，为空不限制
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("seal_type")]
        [Validation(Required=false)]
        public string SealType { get; set; }

        // 签署区Id
        /// <summary>
        /// <b>Example:</b>
        /// <para>52adb35497b141e3893912b3a2ea4f42</para>
        /// </summary>
        [NameInMap("signfield_id")]
        [Validation(Required=false)]
        public string SignfieldId { get; set; }

    }

}
