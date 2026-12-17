// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 关键字位置列表
    public class KeywordsPosition : TeaModel {
        // 关键字
        /// <summary>
        /// <b>Example:</b>
        /// <para>keyword1</para>
        /// </summary>
        [NameInMap("keyword")]
        [Validation(Required=true)]
        public string Keyword { get; set; }

        // 页码
        /// <summary>
        /// <b>Example:</b>
        /// <para>32</para>
        /// </summary>
        [NameInMap("page_index")]
        [Validation(Required=true)]
        public long? PageIndex { get; set; }

        // x坐标
        /// <summary>
        /// <b>Example:</b>
        /// <para>315.43</para>
        /// </summary>
        [NameInMap("pos_x")]
        [Validation(Required=true)]
        public string PosX { get; set; }

        // y坐标
        /// <summary>
        /// <b>Example:</b>
        /// <para>185.65723</para>
        /// </summary>
        [NameInMap("pos_y")]
        [Validation(Required=true)]
        public string PosY { get; set; }

    }

}
